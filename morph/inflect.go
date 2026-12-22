package morph

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ErrUnknown is returned for a word that is not in the data.
var ErrUnknown = errors.New("the word is not in the morphology data, no form was generated")

// ErrNoForm is returned when the word is known but has no such form.
var ErrNoForm = errors.New("the word has no such form")

// ErrAbbreviation is returned for abbreviations that are not in the data.
var ErrAbbreviation = errors.New("the ending of an abbreviation depends on how it is read aloud, no form was generated")

// Form is a generated word form.
type Form struct {
	Number    string   `json:"number,omitempty"`
	Case      string   `json:"case,omitempty"`
	Person    string   `json:"person,omitempty"`
	Tense     string   `json:"tense,omitempty"`
	Possessor string   `json:"possessor,omitempty"`
	Negative  bool     `json:"negative,omitempty"`
	Form      string   `json:"form"`
	Variants  []string `json:"variants,omitempty" jsonschema:"other correct forms with the same meaning"`
}

// Cases lists the six cases in the usual order.
func Cases() []string {
	return []string{"nominative", "genitive", "dative", "accusative", "locative", "ablative"}
}

// Persons lists the person values of verbs. A p at the end means polite.
func Persons() []string {
	return []string{"1sg", "2sg", "2sgp", "3sg", "1pl", "2pl", "2plp", "3pl"}
}

// Tenses lists the tense values that Verb accepts.
func Tenses() []string {
	return []string{"present", "past_definite", "past", "past_habitual", "past_evidential", "future", "conditional", "imperative"}
}

// Possessors lists the possessor values that Noun accepts.
func Possessors() []string {
	return []string{"1sg", "2sg", "2sgp", "3", "1pl", "2pl", "2plp"}
}

var caseTags = map[string]string{
	"nominative": "<nom>", "genitive": "<gen>", "dative": "<dat>",
	"accusative": "<acc>", "locative": "<loc>", "ablative": "<abl>",
}

var possessorTags = map[string]string{
	"": "", "1sg": "<px1sg>", "2sg": "<px2sg>", "2sgp": "<px2sg><frm>", "3": "<px3sp>",
	"1pl": "<px1pl>", "2pl": "<px2pl>", "2plp": "<px2pl><frm>",
}

var personTags = map[string]string{
	"1sg": "<p1><sg>", "2sg": "<p2><sg>", "2sgp": "<p2><frm><sg>", "3sg": "<p3><sg>",
	"1pl": "<p1><pl>", "2pl": "<p2><pl>", "2plp": "<p2><frm><pl>", "3pl": "<p3><pl>",
}

var tenseTags = map[string]string{
	"present": "<aor>", "past_definite": "<ifi>", "past": "<past>", "past_habitual": "<pih>",
	"past_evidential": "<ifi><evid>", "future": "<fut>", "conditional": "<gna_cond>",
}

// Noun generates one form of a noun, name, pronoun, adjective or numeral.
// number is "singular" or "plural"; possessor may be empty.
func (m *Morphology) Noun(lemma, number, possessor, grammaticalCase string) (Form, error) {
	ct, ok := caseTags[grammaticalCase]
	if !ok {
		return Form{}, fmt.Errorf("unknown case %q", grammaticalCase)
	}
	pt, ok := possessorTags[possessor]
	if !ok {
		return Form{}, fmt.Errorf("unknown possessor %q", possessor)
	}
	plural := ""
	switch number {
	case "singular":
	case "plural":
		plural = "<pl>"
	default:
		return Form{}, fmt.Errorf("unknown number %q", number)
	}
	stems := m.nominalStems(lemma)
	if len(stems) == 0 {
		return Form{}, ErrUnknown
	}
	abbr := IsAbbreviation(lemma)
	out := Form{Number: number, Case: grammaticalCase, Possessor: possessor}
	for _, stem := range stems {
		forms := m.generate(stem + plural + pt + ct)
		if len(forms) == 0 {
			continue
		}
		if abbr && (len(forms) > 1 || !strings.HasPrefix(forms[0], lemma)) {
			continue
		}
		for i := range forms {
			forms[i] = capitalLike(lemma, forms[i])
		}
		if grammaticalCase == "ablative" && possessor != "" {
			forms = m.fullAblative(forms, stem+plural+pt)
		}
		out.Form, out.Variants = forms[0], forms[1:]
		return out, nil
	}
	if abbr {
		return Form{}, ErrAbbreviation
	}
	return Form{}, fmt.Errorf("%q: %w", lemma, ErrNoForm)
}

// IsAbbreviation reports whether the word is written in capitals only: БУУ is
// not буу, "steam".
func IsAbbreviation(w string) bool {
	return utf8.RuneCountInString(w) > 1 && w == strings.ToUpper(w) && w != strings.ToLower(w)
}

// capitalLike gives the form a capital letter when the lemma has one: Жылдыз
// can be a name, but the generator knows only the noun жылдыз, "star".
func capitalLike(lemma, form string) string {
	l, _ := utf8.DecodeRuneInString(lemma)
	f, n := utf8.DecodeRuneInString(form)
	if unicode.IsUpper(l) && unicode.IsLower(f) {
		return string(unicode.ToUpper(f)) + form[n:]
	}
	return form
}

// fullAblative puts китебимден before the short китебимен that the generator
// gives. The full form is accepted only if the analyser knows it.
func (m *Morphology) fullAblative(short []string, tags string) []string {
	for _, loc := range m.generate(tags + "<loc>") {
		full := loc + "н"
		if full == short[0] {
			return short
		}
		for _, a := range m.analyser.Lookup(full) {
			if a == tags+"<abl>" {
				return append([]string{full}, short...)
			}
		}
	}
	return short
}

// Declension generates the six cases in both numbers.
func (m *Morphology) Declension(lemma, possessor string) ([]Form, error) {
	var out []Form
	var last error
	for _, n := range []string{"singular", "plural"} {
		for _, c := range Cases() {
			f, err := m.Noun(lemma, n, possessor, c)
			if err != nil {
				last = err
				continue // pronouns and some names have one number only
			}
			out = append(out, f)
		}
	}
	if len(out) == 0 {
		return nil, last
	}
	return out, nil
}

// Verb generates one finite form. The lemma may be the stem (бар) or the
// verbal noun (баруу).
func (m *Morphology) Verb(lemma, tense, person string, negative bool) (Form, error) {
	pt, ok := personTags[person]
	if !ok {
		return Form{}, fmt.Errorf("unknown person %q", person)
	}
	tt, ok := tenseTags[tense]
	if tense == "imperative" {
		// Commands use the imperative for the 2nd person and the optative for
		// the rest; баргыла is an optative too.
		tt, ok = "<opt>", true
		if person == "2sg" || person == "2sgp" || person == "2plp" {
			tt = "<imp>"
		}
	}
	if !ok {
		return Form{}, fmt.Errorf("unknown tense %q", tense)
	}
	stems := m.verbStems(lemma)
	if len(stems) == 0 {
		return Form{}, ErrUnknown
	}
	neg := ""
	if negative {
		neg = "<neg>"
	}
	out := Form{Tense: tense, Person: person, Negative: negative}
	for _, stem := range stems {
		forms := m.generate(stem + neg + tt + pt)
		if negative && tense == "imperative" && person == "1sg" {
			forms = negativeWish(m.generate(stem + "<neg><imp><p2><sg>"))
		}
		if person == "3pl" {
			// The usual plural is барышты, барышсын; барды is correct too.
			forms = appendNew(m.generate(stem+"<coop>"+neg+tt+pt), forms...)
		}
		if negative && tense == "past_definite" {
			// барган жокмун and барбадым are both correct.
			s := stem
			if person == "3pl" {
				s += "<coop>"
			}
			forms = appendNew(forms, m.negativePast(s, person)...)
		}
		if len(forms) > 0 {
			// кеңей- keeps its й: кеңейет, as көбөйөт; кеңеет is met too.
			if base, _ := splitTags(stem); strings.HasSuffix(base, "ей") {
				short := strings.TrimSuffix(base, "й") + "е"
				var full []string
				for _, f := range forms {
					if rest, ok := strings.CutPrefix(f, short); ok {
						full = append(full, base+"е"+rest)
					}
				}
				if len(full) > 0 && strings.HasPrefix(forms[0], short) {
					forms = append(full, forms...)
				} else if len(full) > 0 {
					forms = append(append(forms[:1:1], full...), forms[1:]...)
				}
			}
			out.Form, out.Variants = forms[0], forms[1:]
			return out, nil
		}
	}
	return Form{}, fmt.Errorf("%q: %w", lemma, ErrNoForm)
}

// negativeWish makes барбайын from барба. The generator has no usable form
// here, but the rule is regular: -йын after а, -йин after е, -юн after о (болбоюн),
// -йүн after ө.
func negativeWish(stems []string) []string {
	for _, s := range stems {
		for vowel, end := range wish {
			if strings.HasSuffix(s, vowel) {
				return []string{s + end}
			}
		}
	}
	return nil
}

var wish = map[string]string{"а": "йын", "е": "йин", "о": "юн", "ө": "йүн"}

// negativePast makes барбадым from барба. The generator gives only барган
// жокмун, but the rule is regular: the vowels of the ending follow the last one
// of the stem. A form that the analyser does not accept is left out.
func (m *Morphology) negativePast(stem, person string) []string {
	ends := map[string][2]string{ // барбадыңар, келбедиңер, болбодуңар, көрбөдүңөр
		"а": {"ы", "а"}, "е": {"и", "е"}, "о": {"у", "а"}, "ө": {"ү", "ө"},
	}
	var out []string
	for _, s := range m.generate(stem + "<neg><imp><p2><sg>") {
		for vowel, e := range ends {
			if !strings.HasSuffix(s, vowel) {
				continue
			}
			i := e[0]
			end := map[string]string{
				"1sg": "м", "2sg": "ң", "2sgp": "ң" + i + "з", "3sg": "", "1pl": "к",
				"2pl": "ң" + e[1] + "р", "2plp": "ң" + i + "зд" + e[1] + "р", "3pl": "",
			}[person]
			if w := s + "д" + i + end; m.Known(w) {
				out = append(out, w)
			}
		}
	}
	return out
}

// Conjugation generates a tense for all persons.
func (m *Morphology) Conjugation(lemma, tense string, negative bool) ([]Form, error) {
	var out []Form
	var last error
	for _, p := range Persons() {
		f, err := m.Verb(lemma, tense, p, negative)
		if err != nil {
			last = err
			continue
		}
		out = append(out, f)
	}
	if len(out) == 0 {
		return nil, last
	}
	return out, nil
}

// IsNominal and IsVerb tell which kinds of forms a dictionary word has.
func (m *Morphology) IsNominal(lemma string) bool { return len(m.nominalStems(lemma)) > 0 }

// IsVerb reports whether the word is a verb stem or a verbal noun.
func (m *Morphology) IsVerb(lemma string) bool { return len(m.verbStems(lemma)) > 0 }

func (m *Morphology) generate(tags string) []string {
	// For a few abbreviations the generator gives its inner symbols (КРдA).
	return slices.DeleteFunc(m.generator.Lookup(tags), func(form string) bool {
		return strings.ContainsFunc(form, func(r rune) bool { return unicode.Is(unicode.Cyrillic, r) }) &&
			strings.ContainsFunc(form, func(r rune) bool { return unicode.Is(unicode.Latin, r) })
	})
}

// nominalStems returns "lemma<n>"-like beginnings for the word itself, nouns
// first. A word that is already inflected has none.
func (m *Morphology) nominalStems(word string) []string {
	return m.stems(word, func(raw string, tags []string) (string, bool) {
		stem, ok := strings.CutSuffix(raw, "<nom>")
		if !ok || tags[0] != "prn" && (strings.Contains(stem, "<px") || strings.Contains(stem, "<pl>")) {
			return "", false
		}
		switch tags[0] {
		case "n", "np", "prn", "adj", "num":
			return stem, true
		}
		return "", false
	})
}

func (m *Morphology) verbStems(word string) []string {
	return m.stems(word, func(raw string, tags []string) (string, bool) {
		if tags[0] != "v" {
			return "", false
		}
		if stem, ok := strings.CutSuffix(raw, "<imp><p2><sg>"); ok {
			return stem, true
		}
		return strings.CutSuffix(raw, "<ger><nom>")
	})
}

func (m *Morphology) stems(word string, pick func(string, []string) (string, bool)) []string {
	var out []string
	forms := spellings(word)
	if len(forms) == 1 && word != "" {
		forms = append(forms, title(word)) // бишкек for Бишкек
	}
	for _, form := range forms {
		for _, raw := range m.analyser.Lookup(form) {
			_, tags := splitTags(raw)
			if strings.Contains(raw, "+") || len(tags) == 0 || strings.Contains(raw, "<neg>") {
				continue
			}
			if stem, ok := pick(raw, tags); ok {
				out = appendNew(out, stem)
			}
		}
	}
	rank := func(s string) int {
		_, t := splitTags(s)
		// ал is far more often "he" than any other noun that sounds the same.
		return len(t) + 10*b2i(t[0] == "adj" || t[0] == "num") - 10*b2i(t[0] == "prn") - 10*b2i(slices.Contains(t, "pers"))
	}
	sort.SliceStable(out, func(i, j int) bool { return rank(out[i]) < rank(out[j]) })
	return out
}

func appendNew(list []string, items ...string) []string {
	for _, s := range items {
		found := false
		for _, x := range list {
			found = found || x == s
		}
		if !found {
			list = append(list, s)
		}
	}
	return list
}

// VerbalNouns returns the forms that dictionaries use for a verb: бар gives
// баруу.
func (m *Morphology) VerbalNouns(verb string) []string {
	var out []string
	for _, stem := range m.verbStems(verb) {
		out = appendNew(out, m.generate(stem+"<ger><nom>")...)
	}
	return out
}
