// Package dict looks words up in a small Kyrgyz dictionary with translations
// into Russian and English. The data come from Wiktionary and Wikipedia
// (CC BY-SA 4.0) and are distributed separately.
package dict

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// Example is a sentence with a translation.
type Example struct {
	Text        string `json:"text"`
	Translation string `json:"translation,omitempty"`
}

// Entry is a Kyrgyz word explained in one language.
type Entry struct {
	Word     string    `json:"word"`
	POS      string    `json:"pos,omitempty"`
	Language string    `json:"lang" jsonschema:"language of the glosses: ru or en"`
	Glosses  []string  `json:"glosses"`
	Examples []Example `json:"examples,omitempty"`
}

// Translation is a Russian or an English word with its Kyrgyz translations for
// one sense.
type Translation struct {
	Russian string   `json:"ru,omitempty"`
	English string   `json:"en,omitempty"`
	POS     string   `json:"pos,omitempty"`
	Sense   string   `json:"sense,omitempty"`
	Kyrgyz  []string `json:"ky"`
	Source  string   `json:"source,omitempty" jsonschema:"wikipedia: article titles; teit.dev: added by the project; otherwise Wiktionary"`
}

// Dictionary is an in-memory dictionary, safe for concurrent use. The results
// share its memory: treat them as read-only.
type Dictionary struct {
	entries []Entry
	byWord  map[string][]int            // Kyrgyz word
	byGloss map[string]map[string][]int // language, then word of the gloss
	russian map[string][]Translation    // Russian word
	english map[string][]Translation    // English word
	kyrgyz  map[string][]Translation    // Kyrgyz word
}

// Read loads the two JSON Lines files of the dictionary package.
func Read(entries, translations io.Reader) (*Dictionary, error) {
	d := &Dictionary{
		byWord:  map[string][]int{},
		byGloss: map[string]map[string][]int{"ru": {}, "en": {}},
		russian: map[string][]Translation{},
		english: map[string][]Translation{},
		kyrgyz:  map[string][]Translation{},
	}
	err := lines(entries, func(b []byte) error {
		var e Entry
		if err := json.Unmarshal(b, &e); err != nil {
			return err
		}
		i := len(d.entries)
		d.entries = append(d.entries, e)
		k := key(e.Word)
		d.byWord[k] = append(d.byWord[k], i)
		index := d.byGloss[e.Language]
		if index == nil {
			return fmt.Errorf("unknown language %q", e.Language)
		}
		seen := map[string]bool{}
		for _, g := range e.Glosses {
			for _, w := range glossWords(g) {
				if !seen[w] {
					seen[w] = true
					index[w] = append(index[w], i)
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("dictionary entries: %w", err)
	}
	err = lines(translations, func(b []byte) error {
		var t Translation
		if err := json.Unmarshal(b, &t); err != nil {
			return err
		}
		switch {
		case t.Russian != "":
			k := key(t.Russian)
			d.russian[k] = append(d.russian[k], t)
		case t.English != "":
			k := key(t.English)
			d.english[k] = append(d.english[k], t)
		default:
			return errors.New("a translation without a source word")
		}
		for _, w := range t.Kyrgyz {
			k := key(w)
			d.kyrgyz[k] = append(d.kyrgyz[k], t)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("dictionary translations: %w", err)
	}
	return d, nil
}

func lines(r io.Reader, f func([]byte) error) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 1<<20)
	for n := 1; sc.Scan(); n++ {
		if err := f(sc.Bytes()); err != nil {
			return fmt.Errorf("line %d: %w", n, err)
		}
	}
	return sc.Err()
}

func key(w string) string {
	return strings.ReplaceAll(strings.ToLower(norm.NFC.String(strings.TrimSpace(w))), "ё", "е")
}

var (
	brackets = regexp.MustCompile(`\([^)]*\)`)
	label    = regexp.MustCompile(`^(\p{L}+\. ?)+`) // "спец. ", "разг. "
)

// glossWords returns the equivalents listed in a gloss: "freedom, liberty"
// gives both, "to go" gives "go".
func glossWords(g string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(brackets.ReplaceAllString(g, ""), func(r rune) bool { return r == ',' || r == ';' }) {
		w = label.ReplaceAllString(strings.TrimSpace(w), "")
		w = strings.TrimSuffix(strings.TrimPrefix(key(w), "to "), ".")
		if w != "" && strings.Count(w, " ") < 4 {
			out = append(out, w)
		}
	}
	return out
}

// Kyrgyz finds a Kyrgyz word: its entries, and the Russian and English
// words it translates.
func (d *Dictionary) Kyrgyz(word string) ([]Entry, []Translation) {
	return d.pick(d.byWord[key(word)]), d.kyrgyz[key(word)]
}

// Russian finds Kyrgyz equivalents of a Russian word.
func (d *Dictionary) Russian(word string) ([]Entry, []Translation) {
	return d.pick(d.byGloss["ru"][key(word)]), d.russian[key(word)]
}

// English finds Kyrgyz equivalents of an English word.
func (d *Dictionary) English(word string) ([]Entry, []Translation) {
	k := strings.TrimPrefix(key(word), "to ")
	return d.pick(d.byGloss["en"][k]), d.english[k]
}

func (d *Dictionary) pick(at []int) []Entry {
	var out []Entry
	for _, i := range at {
		out = append(out, d.entries[i])
	}
	return out
}
