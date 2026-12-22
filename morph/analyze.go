// Package morph analyses and generates Kyrgyz word forms.
//
// The code is independent of the language data. The data are two finite-state
// transducers, an analyser and a generator, compiled from Apertium Kyrgyz
// (GPL-3.0) and distributed separately.
package morph

import (
	"regexp"
	"sort"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Morphology analyses and generates words. It is safe for concurrent use.
type Morphology struct {
	analyser, generator *Transducer
}

// New combines an analyser and a generator.
func New(analyser, generator *Transducer) *Morphology {
	return &Morphology{analyser, generator}
}

// Analysis is one reading of a word.
type Analysis struct {
	Lemma     string   `json:"lemma"`
	POS       string   `json:"pos" jsonschema:"part of speech"`
	Number    string   `json:"number,omitempty" jsonschema:"singular or plural; for a 3rd person verb it is absent, because the form serves both"`
	Case      string   `json:"case,omitempty"`
	Possessor string   `json:"possessor,omitempty" jsonschema:"person and number of the owner, for example 1sg in китебим"`
	Person    string   `json:"person,omitempty"`
	Polite    bool     `json:"polite,omitempty"`
	Tense     string   `json:"tense,omitempty" jsonschema:"tense or mood of a verb"`
	VerbForm  string   `json:"verb_form,omitempty" jsonschema:"participle, converb or verbal noun"`
	Voice     []string `json:"voice,omitempty"`
	Negative  bool     `json:"negative,omitempty"`
	Degree    string   `json:"degree,omitempty"`
	Subtype   string   `json:"subtype,omitempty"`
	Ending    string   `json:"ending,omitempty" jsonschema:"part of the word after the stem"`
	Predicate bool     `json:"predicate,omitempty" jsonschema:"the word carries the ending of the verb to be, as in студентмин"`
	Particles []string `json:"particles,omitempty" jsonschema:"attached particles, such as the question particle"`
	Tags      string   `json:"tags" jsonschema:"original tags of the analyser"`
	cost      int
}

var partsOfSpeech = map[string]string{
	"n": "noun", "np": "proper noun", "adj": "adjective", "adv": "adverb", "v": "verb",
	"vaux": "auxiliary verb", "prn": "pronoun", "num": "numeral", "det": "determiner",
	"post": "postposition", "postadv": "particle", "ij": "interjection",
	"cnjcoo": "conjunction", "cnjsub": "conjunction", "cnjadv": "conjunction",
	"abbr": "abbreviation", "cop": "copula",
}

var cases = map[string]string{
	"nom": "nominative", "gen": "genitive", "dat": "dative",
	"acc": "accusative", "loc": "locative", "abl": "ablative",
}

var possessors = map[string]string{
	"px1sg": "1sg", "px2sg": "2sg", "px3sp": "3", "px1pl": "1pl", "px2pl": "2pl", "px3pl": "3pl",
}

var tenses = map[string]string{
	"aor": "present-future", "ifi": "definite past", "past": "past", "pih": "habitual past",
	"fut": "future", "opt": "optative", "imp": "imperative", "pot": "potential", "unac": "not yet",
	"gna_cond": "conditional",
}

var voices = map[string]string{"pass": "passive", "caus": "causative", "coop": "cooperative"}

var subtypes = map[string]string{
	"ant": "personal name", "cog": "family name", "pat": "patronymic", "top": "place name",
	"org": "organization", "pers": "personal", "dem": "demonstrative", "itg": "interrogative",
	"ref": "reflexive", "ind": "indefinite", "qnt": "quantifier", "recip": "reciprocal",
	"ord": "ordinal", "coll": "collective",
}

// Analyse returns the readings of a word, the most likely first, or nil when
// the word is not known. It never guesses.
func (m *Morphology) Analyse(word string) []Analysis {
	word = strings.TrimSpace(norm.NFC.String(word))
	seen := map[string]bool{}
	var out []Analysis
	for i, form := range spellings(word) {
		for _, raw := range m.lookup(form) {
			a, ok := parse(raw, form)
			if !ok {
				continue
			}
			// A capital letter speaks for a name, a small one was tried because
			// any word can start a sentence.
			if i > 0 {
				a.cost++
			}
			if seen[a.key()] {
				continue
			}
			seen[a.key()] = true
			out = append(out, a)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		// On a tie the longer lemma wins: балдар is бала, not бал.
		return a.cost < b.cost || a.cost == b.cost && len(a.Lemma) > len(b.Lemma)
	})
	return out
}

// Known reports whether the word has any reading.
func (m *Morphology) Known(word string) bool {
	for _, form := range spellings(strings.TrimSpace(norm.NFC.String(word))) {
		if m.analyser.Accepts(form) || len(m.lookup(form)) > 0 {
			return true
		}
	}
	return false
}

// The end of барбайын, болбоюн, "let me not".
var negativeWishEnd = regexp.MustCompile(`^(.+)(а|е|о|ө)(йын|йин|юн|йүн)$`)

// lookup adds two regular kinds of forms that the analyser does not have:
// барбайын, and кеңейет and тийет beside кеңеет and тиет.
func (m *Morphology) lookup(form string) []string {
	out := m.analyser.Lookup(form)
	if len(out) > 0 {
		return out
	}
	if p := negativeWishEnd.FindStringSubmatch(form); p != nil && wish[p[2]] == p[3] {
		for _, raw := range m.analyser.Lookup(p[1] + p[2]) {
			if stem, ok := strings.CutSuffix(raw, "<neg><imp><p2><sg>"); ok {
				out = append(out, stem+"<neg><opt><p1><sg>")
			}
		}
	}
	if i := strings.Index(form, "йе"); i > 0 && (strings.HasSuffix(form[:i], "е") || strings.HasSuffix(form[:i], "и")) {
		for _, raw := range m.analyser.Lookup(form[:i] + form[i+len("й"):]) {
			if strings.Contains(raw, "<v>") {
				out = append(out, raw)
			}
		}
	}
	return out
}

// spellings returns the word as it is and the letter cases it may stand for.
func spellings(w string) []string {
	if w == "" {
		return nil
	}
	low := strings.ToLower(w)
	if w == low {
		return []string{w}
	}
	out := []string{w}
	if rs := []rune(w); len(rs) > 1 && w == strings.ToUpper(w) {
		out = append(out, title(low))
	}
	return append(out, low)
}

func title(low string) string {
	rs := []rune(low)
	rs[0] = unicode.ToUpper(rs[0])
	return string(rs)
}

func splitTags(s string) (lemma string, tags []string) {
	i := strings.IndexByte(s, '<')
	if i < 0 {
		return s, nil
	}
	return s[:i], strings.Split(strings.Trim(s[i:], "<>"), "><")
}

func parse(raw, form string) (Analysis, bool) {
	parts := strings.Split(raw, "+")
	lemma, tags := splitTags(parts[0])
	if lemma == "" || len(tags) == 0 || partsOfSpeech[tags[0]] == "" {
		return Analysis{}, false // punctuation
	}
	a := Analysis{Lemma: lemma, POS: partsOfSpeech[tags[0]], Tags: raw, Ending: ending(lemma, form)}
	third, plural := false, false
	for _, t := range tags[1:] {
		a.cost++
		switch {
		case cases[t] != "":
			a.Case = cases[t]
		case possessors[t] != "":
			a.Possessor = possessors[t]
		case tenses[t] != "":
			a.Tense = tenses[t]
		case voices[t] != "":
			a.Voice = append(a.Voice, voices[t])
		case subtypes[t] != "":
			a.Subtype = subtypes[t]
		case strings.HasPrefix(t, "ger"):
			a.VerbForm = "verbal noun"
			a.cost++
		case strings.HasPrefix(t, "gpr"):
			a.VerbForm = "participle"
		case strings.HasPrefix(t, "gna"), strings.HasPrefix(t, "prc"):
			a.VerbForm = "converb"
		default:
			switch t {
			case "sg":
				a.Number = "singular"
			case "pl":
				a.Number, plural = "plural", true
			case "p1", "p2", "p3":
				a.Person, third = t[1:], t == "p3"
			case "frm":
				a.Polite = true
			case "neg":
				a.Negative = true
			case "comp":
				a.Degree = "comparative"
			case "sup":
				a.Degree = "superlative"
			case "evid":
				a.Tense = "evidential past"
			case "subst":
				a.cost += 3 // an adjective or participle used as a noun
			case "attr", "advl":
				a.cost++
			}
		}
	}
	switch a.POS {
	case "verb", "auxiliary verb":
		if a.POS == "auxiliary verb" {
			a.cost += 2
		}
		if a.Person != "" && a.VerbForm == "" {
			a.cost -= 2 // барышты: "they went" before "the going"
		}
		if third && a.VerbForm == "" {
			if plural {
				a.cost++
			}
			a.Number = ""
		}
	case "pronoun":
		a.cost -= 3 // ага is far more often "to him" than "elder brother"
	case "noun", "proper noun":
		if a.Number == "" && a.Case != "" {
			a.Number = "singular"
		}
	}
	for _, p := range parts[1:] {
		l, t := splitTags(p)
		if len(t) > 0 && t[0] == "cop" {
			if strings.Contains(p, "<p3>") {
				return Analysis{}, false // the zero ending: every noun has this reading
			}
			a.Predicate = true
			for _, x := range t {
				switch x {
				case "p1", "p2":
					a.Person = x[1:]
				case "frm":
					a.Polite = true
				}
			}
		} else {
			a.Particles = append(a.Particles, l)
		}
		a.cost += 4
	}
	return a, true
}

// key identifies readings that are the same for a reader: transitivity and the
// finer kinds of participles do not count.
func (a Analysis) key() string {
	return strings.Join([]string{a.Lemma, a.POS, a.Number, a.Case, a.Possessor, a.Person, a.Tense,
		a.VerbForm, strings.Join(a.Voice, "."), a.Degree, a.Subtype, strings.Join(a.Particles, "."),
		string(rune('0' + b2i(a.Polite) + 2*b2i(a.Negative) + 4*b2i(a.Predicate)))}, "|")
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// ending is what follows the longest common beginning of the lemma and the
// form, compared without letter case: китеп, китебимден gives "бимден".
func ending(lemma, form string) string {
	l, f := []rune(strings.ToLower(lemma)), []rune(strings.ToLower(form))
	i := 0
	for i < len(l) && i < len(f) && l[i] == f[i] {
		i++
	}
	return string(f[i:])
}
