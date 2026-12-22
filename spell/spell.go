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
)

// Reason tells what a suggestion changes.
type Reason string

// Reasons.
const (
	SpecialLetter Reason = "ө, ү or ң typed as о, у or н, or the reverse"
	LatinLetter   Reason = "letters of another alphabet"
	Missing       Reason = "missing letter"
	Extra         Reason = "extra letter"
	Wrong         Reason = "wrong letter"
	Swapped       Reason = "swapped letters"
)

// Suggestion is a possible correction.
type Suggestion struct {
	Word   string `json:"word"`
	Reason Reason `json:"reason"`
}

// Issue is a word that needs attention.
type Issue struct {
	Word        string       `json:"word"`
	Offset      int          `json:"offset" jsonschema:"0-based character offset in the text after NFC"`
	Status      Status       `json:"status" jsonschema:"error, or unsure when the word may be correct"`
	Suggestions []Suggestion `json:"suggestions,omitempty"`
}

// Checker checks words against a morphology and a frequency list.
type Checker struct {
	Known func(word string) bool // the word can be analysed
	Rank  func(word string) int  // place in the frequency list, 0 if absent
}

const (
	alphabet = "абвгдеёжзийклмнңоөпрстуүфхцчшщъыьэюя"
	// A word outside the morphology is trusted as a suggestion only when it is
	// this frequent.
	trustedRank = 20_000
	maxLength   = 40
)

// Check returns the words of the text that are wrong or unknown, and the
// number of words checked. Latin words, numbers and abbreviations are skipped.
func (c Checker) Check(text string, maxSuggestions int) (issues []Issue, words int) {
	rs := []rune(norm.NFC.String(text))
	type verdict struct {
		status Status
		list   []Suggestion
	}
	cache := map[string]verdict{}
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
		for j < len(rs) && (unicode.IsLetter(rs[j]) || rs[j] == '-' && j+1 < len(rs) && unicode.IsLetter(rs[j+1])) {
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
			v, ok := cache[key]
			if !ok {
				v.status, v.list = c.word(word, name, maxSuggestions)
				cache[key] = v
			}
			if v.status != "" {
				issues = append(issues, Issue{word, i, v.status, v.list})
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

func (c Checker) word(w string, name bool, limit int) (Status, []Suggestion) {
	if fixed := normalize.Text(w).Text; fixed != w {
		return Error, []Suggestion{{fixed, LatinLetter}}
	}
	if c.known(w) {
		return "", nil
	}
	if utf8.RuneCountInString(w) > maxLength {
		return Unsure, nil
	}
	list, letters := c.suggest(w, limit)
	switch {
	case letters:
		// "чон" is common on the web, but чоң is a known word and more common.
		return Error, list
	case name, c.Rank(w) > 0, len(list) == 0:
		return Unsure, list
	}
	return Error, list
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
	for i := range rs {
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
