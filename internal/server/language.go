package server

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/text/unicode/norm"

	"github.com/Teit-Dev/kyrgyz-mcp/dict"
	"github.com/Teit-Dev/kyrgyz-mcp/internal/data"
	"github.com/Teit-Dev/kyrgyz-mcp/morph"
	"github.com/Teit-Dev/kyrgyz-mcp/normalize"
	"github.com/Teit-Dev/kyrgyz-mcp/spell"
	"github.com/Teit-Dev/kyrgyz-mcp/wordfreq"
)

// Limits of one answer.
const (
	maxAnalysedWords = 300
	maxReadings      = 4
	maxEntries       = 20
)

type analyzeIn struct {
	Text string `json:"text" jsonschema:"a word or a short text"`
	All  bool   `json:"all,omitempty" jsonschema:"give every reading of a word instead of the most likely ones"`
}

type wordAnalysis struct {
	Word       string           `json:"word"`
	Found      bool             `json:"found" jsonschema:"false when the word is not in the data; nothing is guessed"`
	Readings   []morph.Analysis `json:"readings,omitempty" jsonschema:"the most likely reading first; context is not taken into account"`
	More       int              `json:"more,omitempty" jsonschema:"number of less likely readings left out"`
	Confidence string           `json:"confidence,omitempty" jsonschema:"high for a single reading, medium for several"`
}

type analyzeOut struct {
	Words  []wordAnalysis `json:"words"`
	Source Source         `json:"source"`
}

type inflectIn struct {
	Lemma     string `json:"lemma" jsonschema:"dictionary form: a noun, name, pronoun, adjective or numeral, or a verb as a stem (бар) or a verbal noun (баруу)"`
	Kind      string `json:"kind,omitempty" jsonschema:"noun or verb; needed only when the word can be both"`
	Number    string `json:"number,omitempty" jsonschema:"for nouns"`
	Possessor string `json:"possessor,omitempty" jsonschema:"for nouns: whose it is; 1sg my, 2sg your, 2sgp your (polite), 3 his, her or their, 1pl our, 2pl and 2plp your (several people)"`
	Case      string `json:"case,omitempty" jsonschema:"for nouns; without case and number the whole table is returned"`
	Tense     string `json:"tense,omitempty" jsonschema:"for verbs; present by default. past_definite: барды, past: барган, past_habitual: барчу, past_evidential: барыптыр, future: барар, conditional: барса"`
	Person    string `json:"person,omitempty" jsonschema:"for verbs; without it the whole table is returned. p at the end means polite: 2sgp is сиз"`
	Negative  bool   `json:"negative,omitempty" jsonschema:"for verbs"`
}

type inflectOut struct {
	Lemma  string       `json:"lemma"`
	Kind   string       `json:"kind"`
	Forms  []morph.Form `json:"forms"`
	Guess  bool         `json:"guess,omitempty" jsonschema:"true when the word is not in the data and the forms follow the general rules; borrowed words may differ"`
	Source Source       `json:"source"`
}

type spellIn struct {
	Text           string `json:"text" jsonschema:"text to check"`
	MaxSuggestions int    `json:"max_suggestions,omitempty" jsonschema:"suggestions for one word, 1 to 10, 3 by default"`
}

type spellOut struct {
	Words   int           `json:"words" jsonschema:"number of words checked"`
	Issues  []spell.Issue `json:"issues" jsonschema:"only words that are wrong or unknown"`
	Sources []Source      `json:"sources"`
}

type dictionaryIn struct {
	Word string `json:"word" jsonschema:"a word or a short expression"`
	From string `json:"from,omitempty" jsonschema:"language of the word: ky (default), ru or en"`
}

type dictionaryOut struct {
	Word         string             `json:"word"`
	Found        bool               `json:"found"`
	Lemma        string             `json:"lemma,omitempty" jsonschema:"dictionary form that was looked up, when it differs from the word"`
	Entries      []dict.Entry       `json:"entries,omitempty"`
	Translations []dict.Translation `json:"translations,omitempty" jsonschema:"Russian and English words with their Kyrgyz translations"`
	Source       Source             `json:"source"`
}

func packageSource(name string) Source {
	p, err := data.Find(name)
	if err != nil {
		panic(err)
	}
	return Source{p.Source, p.License}
}

func strs(list []string) []any {
	out := make([]any, len(list))
	for i, s := range list {
		out[i] = s
	}
	return out
}

func addLanguageTools(s *mcp.Server, c Config) {
	l := language{c.Data}

	add(s, c, "ky_analyze", "Analyse Kyrgyz words",
		"Break Kyrgyz words down: dictionary form, part of speech, case, number, possessor, tense, person, ending. Unknown words are reported as not found.",
		nil, func(in analyzeIn) string { return in.Text }, l.analyze)

	add(s, c, "ky_inflect", "Decline or conjugate a Kyrgyz word",
		"Generate a form of a Kyrgyz word or its whole table: cases, plural and possessor for nouns; tenses and persons for verbs. Example: китеп, plural, dative gives китептерге. For a full name or a phrase the last word is declined.",
		enums{
			"kind": {"noun", "verb"}, "number": {"singular", "plural"},
			"case": strs(morph.Cases()), "possessor": strs(morph.Possessors()),
			"tense": strs(morph.Tenses()), "person": strs(morph.Persons()),
		},
		func(in inflectIn) string { return in.Lemma }, l.inflect)

	add(s, c, "ky_spellcheck", "Check Kyrgyz spelling",
		"Find misspelled words in a Kyrgyz text and suggest corrections, above all о, у, н typed instead of ө, ү, ң. Status unsure means the word may be correct: a name, a new or a rare word. Status context means the word exists, but a much more frequent one differs only in ө, ү, ң (учун and үчүн): decide by the sentence. Grammar and word choice are not checked.",
		nil, func(in spellIn) string { return in.Text }, l.spellcheck)

	add(s, c, "ky_dictionary", "Look up a word",
		"Translate a word between Kyrgyz and Russian or English, with examples when there are any. The dictionary is not complete: a missing word is not a mistake.",
		enums{"from": {"ky", "ru", "en"}},
		func(in dictionaryIn) string { return in.Word }, l.dictionary)
}

type language struct{ data *data.Store }

func (l language) analyze(in analyzeIn) (analyzeOut, error) {
	m, err := l.data.Morphology()
	if err != nil {
		return analyzeOut{}, err
	}
	text, _ := normalize.StripStress(norm.NFC.String(in.Text))
	words := strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) && r != '-' })
	words = slices.DeleteFunc(words, func(w string) bool { return strings.Trim(w, "-") == "" })
	if len(words) == 0 {
		return analyzeOut{}, errors.New("the text has no words")
	}
	if len(words) > maxAnalysedWords {
		return analyzeOut{}, fmt.Errorf("the text has %d words, the limit is %d: split it into parts", len(words), maxAnalysedWords)
	}
	out := analyzeOut{Source: packageSource("morphology")}
	for _, w := range words {
		w = strings.Trim(w, "-")
		r := wordAnalysis{Word: w, Readings: m.Analyse(w)}
		if n := len(r.Readings); n > 0 {
			r.Found, r.Confidence = true, high
			if n > 1 {
				r.Confidence = medium
			}
			if n > maxReadings && !in.All {
				r.Readings, r.More = r.Readings[:maxReadings], n-maxReadings
			}
		}
		out.Words = append(out.Words, r)
	}
	return out, nil
}

func (l language) inflect(in inflectIn) (inflectOut, error) {
	m, err := l.data.Morphology()
	if err != nil {
		return inflectOut{}, err
	}
	lemma := strings.TrimSpace(norm.NFC.String(in.Lemma))
	if lemma == "" {
		return inflectOut{}, errors.New("give a lemma")
	}
	// Of a full name or a phrase only the last word changes: Садыр Жапаровго.
	before, shown := "", ""
	if i := strings.LastIndexByte(lemma, ' '); i >= 0 && !m.IsNominal(lemma) && !m.IsVerb(lemma) {
		before, lemma = strings.TrimSpace(lemma[:i])+" ", lemma[i+1:]
	}
	number := ""
	if in.Possessor == "" && in.Kind != "verb" && !m.IsNominal(lemma) {
		// проспектиси, Бишкек шаары: the word has its possessive ending already.
		for _, a := range m.Analyse(lemma) {
			if a.Possessor == "3" && a.Case == "nominative" && !a.Predicate && strings.HasSuffix(a.POS, "noun") {
				shown = before + lemma
				lemma, in.Possessor, number = a.Lemma, a.Possessor, a.Number
				if in.Number == "" && in.Case == "" {
					in.Case = "all"
				}
				break
			}
		}
	}
	forNoun := in.Number != "" || in.Case != "" || in.Possessor != ""
	forVerb := in.Tense != "" || in.Person != "" || in.Negative
	kind := in.Kind
	if kind == "" {
		noun, verb := m.IsNominal(lemma), m.IsVerb(lemma)
		switch {
		case noun && verb && !forVerb && capital(lemma):
			kind = "noun" // Улан, Канат, Жеңиш are names
		case !noun && !verb && forVerb:
			return inflectOut{}, unknownWord(m, lemma)
		case !noun && !verb:
			kind = "noun"
		case forNoun && !forVerb, !verb:
			kind = "noun"
		case forVerb && !forNoun, !noun:
			kind = "verb"
		case strings.HasSuffix(lemma, "уу") || strings.HasSuffix(lemma, "үү") || strings.HasSuffix(lemma, "оо") || strings.HasSuffix(lemma, "өө"):
			// баруу is the usual dictionary form of a verb, but it is a noun too.
			return inflectOut{}, fmt.Errorf("%q can be a verb or a noun: set kind", lemma)
		default:
			return inflectOut{}, fmt.Errorf("%q can be a noun or a verb: set kind", lemma)
		}
	}
	if kind == "noun" && forVerb || kind == "verb" && forNoun {
		return inflectOut{}, errors.New("number, case and possessor are for nouns; tense, person and negative are for verbs")
	}

	out := inflectOut{Lemma: or(shown, before+lemma), Kind: kind, Source: packageSource("morphology")}
	var one morph.Form
	switch {
	case in.Case == "all": // a table in the number that the word already has
		for _, c := range morph.Cases() {
			if one, err = m.Noun(lemma, or(number, "singular"), in.Possessor, c); err != nil {
				break
			}
			out.Forms = append(out.Forms, one)
		}
	case kind == "noun" && in.Case == "" && in.Number == "":
		out.Forms, err = m.Declension(lemma, in.Possessor)
	case kind == "noun":
		one, err = m.Noun(lemma, or(in.Number, or(number, "singular")), in.Possessor, or(in.Case, "nominative"))
		out.Forms = []morph.Form{one}
	case kind == "verb" && in.Person == "":
		out.Forms, err = m.Conjugation(lemma, or(in.Tense, "present"), in.Negative)
	case kind == "verb":
		one, err = m.Verb(lemma, or(in.Tense, "present"), in.Person, in.Negative)
		out.Forms = []morph.Form{one}
	default:
		err = errors.New("kind must be noun or verb")
	}
	if errors.Is(err, morph.ErrUnknown) {
		err = unknownWord(m, lemma)
		if kind == "noun" && in.Possessor == "" && (capital(lemma) || len(m.Analyse(lemma)) == 0 && wordfreq.Rank(lemma) > 0) {
			if out.Forms = guess(lemma, in.Number, in.Case); out.Forms != nil {
				out.Guess, out.Source, err = true, own("vowel harmony rules"), nil
			}
		}
	}
	if err != nil {
		return inflectOut{}, err
	}
	if before != "" {
		for i := range out.Forms {
			f := &out.Forms[i]
			f.Form = before + f.Form
			f.Variants = slices.Clone(f.Variants)
			for j := range f.Variants {
				f.Variants[j] = before + f.Variants[j]
			}
		}
	}
	return out, nil
}

// unknownWord explains why nothing was generated: китептер is a known word, but
// not a dictionary form.
func unknownWord(m *morph.Morphology, w string) error {
	for _, a := range m.Analyse(w) {
		if !strings.EqualFold(a.Lemma, w) {
			return fmt.Errorf("%q is a form of %q: give the dictionary form", w, a.Lemma)
		}
	}
	if morph.IsAbbreviation(w) {
		return morph.ErrAbbreviation
	}
	return morph.ErrUnknown
}

// capital tells a name: Турсун is not a form of тур.
func capital(w string) bool {
	r, _ := utf8.DecodeRuneInString(w)
	return unicode.IsUpper(r)
}

// guess declines an unknown word by the rules, or returns nil.
func guess(lemma, number, grammaticalCase string) []morph.Form {
	numbers, cases := []string{or(number, "singular")}, []string{or(grammaticalCase, "nominative")}
	if number == "" && grammaticalCase == "" {
		numbers, cases = []string{"singular", "plural"}, morph.Cases()
	}
	var out []morph.Form
	for _, n := range numbers {
		for _, c := range cases {
			f, ok := morph.GuessNoun(lemma, n, c)
			if !ok {
				return nil
			}
			out = append(out, f)
		}
	}
	return out
}

func or(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

func (l language) checker() (spell.Checker, error) {
	m, err := l.data.Morphology()
	if err != nil {
		return spell.Checker{}, err
	}
	return spell.Checker{Known: m.Known, Rank: wordfreq.Rank}, nil
}

func (l language) spellcheck(in spellIn) (spellOut, error) {
	c, err := l.checker()
	if err != nil {
		return spellOut{}, err
	}
	limit := in.MaxSuggestions
	if limit == 0 {
		limit = 3
	}
	if limit < 1 || limit > 10 {
		return spellOut{}, errors.New("max_suggestions must be from 1 to 10")
	}
	issues, words := c.Check(in.Text, limit)
	if issues == nil {
		issues = []spell.Issue{}
	}
	return spellOut{words, issues, []Source{packageSource("morphology"), frequencySource}}, nil
}

var frequencySource = Source{"word frequencies counted on MADLAD-400", "ODC-BY"}

// restore puts ө, ү, ң back in the words of a text, and returns the changes.
func (l language) restore(text string) (string, []normalize.Change, error) {
	c, err := l.checker()
	if err != nil {
		return "", nil, err
	}
	var changes []normalize.Change
	at := map[string]int{}
	var b strings.Builder
	for len(text) > 0 {
		n := strings.IndexFunc(text, func(r rune) bool { return !unicode.IsLetter(r) })
		if n < 0 {
			n = len(text)
		}
		if n == 0 {
			_, n = utf8.DecodeRuneInString(text)
			b.WriteString(text[:n])
		} else {
			w := text[:n]
			f := c.Restore(w)
			if f != w {
				i, ok := at[w]
				if !ok {
					i = len(changes)
					at[w] = i
					changes = append(changes, normalize.Change{Rule: "restored_letter", Before: w, After: f})
				}
				changes[i].Count++
			}
			b.WriteString(f)
		}
		text = text[n:]
	}
	return b.String(), changes, nil
}

func (l language) dictionary(in dictionaryIn) (dictionaryOut, error) {
	d, err := l.data.Dictionary()
	if err != nil {
		return dictionaryOut{}, err
	}
	word := strings.Trim(norm.NFC.String(in.Word), " \t\n.,;:!?\"«»“”()")
	if word == "" {
		return dictionaryOut{}, errors.New("give a word")
	}
	out := dictionaryOut{Word: word, Source: packageSource("dictionary")}
	switch in.From {
	case "", "ky":
		out.Entries, out.Translations = d.Kyrgyz(word)
		if len(out.Entries)+len(out.Translations) > 0 {
			break
		}
		// Try dictionary forms if the morphology package is there.
		m, err := l.data.Morphology()
		if err != nil {
			break
		}
		for _, a := range m.Analyse(word) {
			lemmas := []string{a.Lemma}
			if strings.HasSuffix(a.POS, "verb") && a.POS != "adverb" {
				// Dictionaries list verbs as verbal nouns: баруу.
				lemmas = append(m.VerbalNouns(a.Lemma), a.Lemma)
			}
			for _, lemma := range lemmas {
				if out.Entries, out.Translations = d.Kyrgyz(lemma); len(out.Entries)+len(out.Translations) > 0 {
					out.Lemma = lemma
					break
				}
			}
			if out.Lemma != "" {
				break
			}
		}
	case "ru":
		out.Entries, out.Translations = d.Russian(word)
	case "en":
		out.Entries, out.Translations = d.English(word)
	default:
		return dictionaryOut{}, errors.New("from must be ky, ru or en")
	}
	out.Found = len(out.Entries)+len(out.Translations) > 0
	out.Entries = out.Entries[:min(len(out.Entries), maxEntries)]
	out.Translations = out.Translations[:min(len(out.Translations), maxEntries)]
	return out, nil
}
