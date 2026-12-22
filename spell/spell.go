// Package spell finds misspelled Kyrgyz words and suggests corrections.
package spell

import (
	"math"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/Teit-Dev/kyrgyz-mcp/normalize"
)

// Status of a reported word.
type Status string

const (
	// Error means the word is most likely misspelled.
	Error Status = "error"
	// Unsure means the word is not in the morphology data, but it is used in
	// real texts, looks like a name, or resembles no known word.
	Unsure Status = "unsure"
	// Context means the word exists, but another word that differs only in ө, ү,
	// ң is far more frequent: учун and үчүн, жаны and жаңы. The sentence decides.
	Context Status = "context"
)

// Reason tells what a suggestion changes.
type Reason string

// Reasons.
const (
	SpecialLetter Reason = "special_letter" // ө, ү, ң typed as о, у, н, or the reverse
	OtherAlphabet Reason = "other_alphabet" // a Latin or a variant letter
	Missing       Reason = "missing_letter"
	Extra         Reason = "extra_letter"
	Wrong         Reason = "wrong_letter"
	Swapped       Reason = "swapped_letters"
)

// Suggestion is a possible correction.
type Suggestion struct {
	Word   string `json:"word"`
	Reason Reason `json:"reason" jsonschema:"special_letter: ө, ү, ң typed as о, у, н or the reverse; other_alphabet, missing_letter, extra_letter, wrong_letter, swapped_letters"`
}

// Issue is a word that needs attention, with all its places in the text.
type Issue struct {
	Word        string       `json:"word"`
	Offsets     []int        `json:"offsets" jsonschema:"0-based character offsets in the text after NFC"`
	Status      Status       `json:"status" jsonschema:"error; unsure when the word may be correct; context when the word exists but a much more frequent one differs only in ө, ү, ң"`
	Suggestions []Suggestion `json:"suggestions,omitempty"`
}

// Checker checks words against a morphology and a frequency list. Both
// functions must be set and safe for concurrent use.
type Checker struct {
	Known func(word string) bool // the word can be analysed
	Rank  func(word string) int  // place in the frequency list, 0 if absent
}

const (
	alphabet = "абвгдеёжзийклмнңоөпрстуүфхцчшщъыьэюя"
	// A word outside the morphology is trusted as a suggestion only when it is
	// this frequent.
	trustedRank = 20_000
	// Longer words get no suggestions, and one text gets suggestions for so many
	// different words: the search is the only slow part.
	maxLength    = 25
	maxSuggested = 300
	contextRank  = 1000 // more frequent words are never in doubt
	contextTimes = 6    // how much more frequent the other word must be
)

// Check returns the words of the text that are wrong or unknown, and the
// number of words checked. Latin words, numbers and abbreviations are skipped.
func (c Checker) Check(text string, maxSuggestions int) (issues []Issue, words int) {
	rs := []rune(norm.NFC.String(text))
	seen := map[string]int{} // place in issues, or -1 for a good word
	suggested := 0
	sentence := true // the next word starts a sentence
	for i := 0; i < len(rs); {
		if !unicode.IsLetter(rs[i]) {
			if strings.ContainsRune(".!?\n…", rs[i]) {
				sentence = true
			}
			i++
			continue
		}
		j := i
		for j < len(rs) && (unicode.IsLetter(rs[j]) || unicode.Is(unicode.Mn, rs[j]) || rs[j] == '-' && j+1 < len(rs) && unicode.IsLetter(rs[j+1])) {
			j++
		}
		word := string(rs[i:j])
		digit := i > 0 && (unicode.IsDigit(rs[i-1]) || rs[i-1] == '-' && i > 1 && unicode.IsDigit(rs[i-2]))
		start := sentence
		sentence = false
		if hasCyrillic(word) && !digit && !abbreviation(word) {
			words++
			name := !start && unicode.IsUpper(rs[i])
			key := word
			if name {
				key += "\x00"
			}
			at, ok := seen[key]
			if !ok {
				plain, _ := normalize.StripStress(word)
				status, list, slow := c.word(plain, name, maxSuggestions, suggested < maxSuggested)
				if slow {
					suggested++
				}
				at = -1
				if status != "" {
					at = len(issues)
					issues = append(issues, Issue{Word: word, Status: status, Suggestions: list})
				}
				seen[key] = at
			}
			if at >= 0 {
				issues[at].Offsets = append(issues[at].Offsets, i)
			}
		}
		i = j
	}
	return issues, words
}

func hasCyrillic(w string) bool {
	return strings.ContainsFunc(w, func(r rune) bool { return unicode.Is(unicode.Cyrillic, r) })
}

// abbreviation accepts one letter and short all-caps words, also with an
// ending: АКШ, БШКнын. Short words of an all-caps heading are skipped with them.
func abbreviation(w string) bool {
	rs := []rune(w)
	if len(rs) == 1 {
		return true
	}
	caps := 0
	for caps < len(rs) && unicode.IsUpper(rs[caps]) {
		caps++
	}
	return caps >= 2 && caps <= 6 && (caps == len(rs) || unicode.IsLower(rs[caps]))
}

func (c Checker) known(w string) bool {
	if c.Known(w) {
		return true
	}
	parts := strings.Split(w, "-")
	if len(parts) < 2 {
		return false
	}
	for _, p := range parts {
		if !c.Known(p) {
			return false
		}
	}
	return true
}

// word judges one word. slow is true when suggestions were searched for, which
// happens only if search is true.
func (c Checker) word(w string, name bool, limit int, search bool) (status Status, list []Suggestion, slow bool) {
	if fixed := normalize.Text(w).Text; fixed != w {
		return Error, []Suggestion{{fixed, OtherAlphabet}}, false
	}
	if c.known(w) {
		if other := c.other(w); other != "" && !name {
			return Context, []Suggestion{{sameCase(w, other), SpecialLetter}}, false
		}
		return "", nil, false
	}
	if !search || utf8.RuneCountInString(w) > maxLength {
		return Unsure, nil, false
	}
	list, letters := c.suggest(w, limit)
	switch {
	case letters:
		// "чон" is common on the web, but чоң is a known word and more common.
		return Error, list, true
	case name, c.Rank(w) > 0, len(list) == 0:
		return Unsure, list, true
	}
	return Error, list, true
}

// other returns a word that the known word w was probably meant to be.
func (c Checker) other(w string) string {
	low := strings.ToLower(w)
	own := c.Rank(low)
	if own > 0 && own < contextRank {
		return ""
	}
	most := 3000
	if r, _ := utf8.DecodeRuneInString(w); unicode.IsUpper(r) {
		most = 300 // Дениз at the start of a sentence is a name, Жаны is not
	}
	best, at := "", 0
	for _, s := range swapSpecial(low) {
		// The mistake goes one way: о for ө, because keyboards lack ө.
		if back(low, s) {
			continue
		}
		if r := c.Rank(s); r > 0 && (at == 0 || r < at) && c.known(s) {
			best, at = s, r
		}
	}
	if at == 0 || at > most || own > 0 && own < contextTimes*at {
		return ""
	}
	return best
}

type candidate struct {
	Suggestion
	cost float64
}

// suggest returns the best corrections. letters is true when the first one
// only restores ө, ү, ң and is more frequent than the word itself.
func (c Checker) suggest(w string, limit int) (list []Suggestion, letters bool) {
	low := strings.ToLower(w)
	best := map[string]candidate{}
	try := func(s string, r Reason, cost float64) {
		if s == low || s == "" {
			return
		}
		rank := c.Rank(s)
		if (rank == 0 || rank > trustedRank) && !c.known(s) {
			return
		}
		if rank == 0 {
			rank = 200_000
		}
		cost += math.Log10(float64(rank)) / 2
		if old, ok := best[s]; !ok || cost < old.cost {
			best[s] = candidate{Suggestion{s, r}, cost}
		}
	}

	for _, s := range swapSpecial(low) {
		try(s, SpecialLetter, 0)
	}
	rs := []rune(low)
	short := len(rs) <= 2 // anything is one letter away from a short word
	for i := range rs {
		if short {
			break
		}
		if i+1 < len(rs) && rs[i] != rs[i+1] {
			s := append([]rune(nil), rs...)
			s[i], s[i+1] = s[i+1], s[i]
			try(string(s), Swapped, 1.5)
		}
		cost := 1.7
		if i > 0 && rs[i] == rs[i-1] {
			cost = 1.2 // a doubled letter
		}
		try(string(rs[:i])+string(rs[i+1:]), Extra, cost)
		for _, r := range alphabet {
			if r != rs[i] {
				try(string(rs[:i])+string(r)+string(rs[i+1:]), Wrong, 2)
			}
		}
	}
	for i := 0; i <= len(rs); i++ {
		for _, r := range alphabet {
			cost := 1.7
			if i > 0 && rs[i-1] == r {
				cost = 1.2 // суу typed as су
			} else if short {
				continue
			}
			try(string(rs[:i])+string(r)+string(rs[i:]), Missing, cost)
		}
	}

	all := make([]candidate, 0, len(best))
	for _, x := range best {
		all = append(all, x)
	}
	sort.Slice(all, func(i, j int) bool {
		return all[i].cost < all[j].cost || all[i].cost == all[j].cost && all[i].Word < all[j].Word
	})
	if len(all) > 0 && all[0].Reason == SpecialLetter {
		own, other := c.Rank(low), c.Rank(all[0].Word)
		letters = own == 0 || other > 0 && other < own
	}
	for _, x := range all[:min(len(all), max(limit, 0))] {
		x.Word = sameCase(w, x.Word)
		list = append(list, x.Suggestion)
	}
	return list, letters
}

var special = map[rune]rune{'о': 'ө', 'ө': 'о', 'у': 'ү', 'ү': 'у', 'н': 'ң', 'ң': 'н'}

// swapSpecial returns the word with every combination of о/ө, у/ү, н/ң.
func swapSpecial(low string) []string {
	rs := []rune(low)
	var at []int
	for i, r := range rs {
		if special[r] != 0 {
			at = append(at, i)
		}
	}
	if len(at) == 0 || len(at) > 8 {
		return nil
	}
	out := make([]string, 0, 1<<len(at)-1)
	for mask := 1; mask < 1<<len(at); mask++ {
		s := append([]rune(nil), rs...)
		for b, i := range at {
			if mask&(1<<b) != 0 {
				s[i] = special[s[i]]
			}
		}
		out = append(out, string(s))
	}
	return out
}

// back reports whether b has о, у or н where a has ө, ү or ң.
func back(a, b string) bool {
	x, y := []rune(a), []rune(b)
	for i := range x {
		if x[i] != y[i] && strings.ContainsRune("өүң", x[i]) {
			return true
		}
	}
	return false
}

// Restore returns the word with ө, ү, ң put back when the word is unknown and
// one spelling is clearly the best; otherwise it returns the word unchanged.
func (c Checker) Restore(w string) string {
	if c.known(w) || !hasCyrillic(w) || abbreviation(w) {
		return w
	}
	var found []string
	for _, s := range swapSpecial(strings.ToLower(w)) {
		if c.known(s) {
			found = append(found, s)
		}
	}
	rank := func(s string) int {
		if r := c.Rank(s); r > 0 {
			return r
		}
		return 1_000_000
	}
	sort.SliceStable(found, func(i, j int) bool { return rank(found[i]) < rank(found[j]) })
	if len(found) == 0 || len(found) > 1 && rank(found[1]) < 10*rank(found[0]) {
		return w
	}
	return sameCase(w, found[0])
}

func sameCase(like, w string) string {
	rs := []rune(like)
	switch {
	case !unicode.IsUpper(rs[0]):
		return w
	case len(rs) > 1 && like == strings.ToUpper(like):
		return strings.ToUpper(w)
	}
	r, n := utf8.DecodeRuneInString(w)
	return string(unicode.ToUpper(r)) + w[n:]
}
