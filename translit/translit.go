// Package translit converts Kyrgyz text between Cyrillic and Latin.
//
// Kyrgyz has no official Latin alphabet. Every scheme here is a romanization
// convention, not an orthography.
package translit

import (
	"fmt"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Scheme names a romanization scheme.
type Scheme string

const (
	// BGN is BGN/PCGN, used for geographic names. It is the default.
	BGN Scheme = "bgn_pcgn"
	// Turkic is the Common Turkic Alphabet.
	Turkic Scheme = "common_turkic"
	// Passport is the ICAO Doc 9303 table used for names in travel documents.
	Passport Scheme = "passport"
)

// Info describes a scheme.
type Info struct {
	Scheme     Scheme `json:"scheme"`
	Title      string `json:"title"`
	Purpose    string `json:"purpose"`
	Reversible bool   `json:"reversible"`
	Note       string `json:"note"`
}

// Schemes lists the supported schemes, the default one first.
func Schemes() []Info {
	return []Info{
		{BGN, "BGN/PCGN", "Geographic names, general use", true,
			"Unofficial as an alphabet. Reverse conversion is approximate: й and ы are both y, ң and нг are both ng."},
		{Turkic, "Common Turkic Alphabet", "Text close to other Turkic Latin alphabets", true,
			"Unofficial. Reverse conversion is approximate, but has fewer ambiguities than BGN/PCGN."},
		{Passport, "ICAO Doc 9303", "Names as in passports, tickets and forms", false,
			"ICAO has no entries for ө, ү, ң; they are written o, u, n by convention. A name already printed in a document takes precedence."},
	}
}

// Parse returns the scheme with the given name; an empty name means BGN.
func Parse(name string) (Scheme, error) {
	switch s := Scheme(strings.ToLower(strings.TrimSpace(name))); s {
	case "":
		return BGN, nil
	case BGN, Turkic, Passport:
		return s, nil
	}
	return "", fmt.Errorf("%w %q: use %s, %s or %s", ErrUnknownScheme, name, BGN, Turkic, Passport)
}

// Alphabet is the Kyrgyz Cyrillic alphabet, 36 letters.
const Alphabet = "абвгдеёжзийклмнңоөпрстуүфхцчшщъыьэюя"

var common = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "yo",
	'з': "z", 'и': "i", 'й': "y", 'к': "k", 'л': "l", 'м': "m", 'н': "n",
	'о': "o", 'ө': "ö", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u",
	'ү': "ü", 'ф': "f", 'ц': "ts", 'э': "e", 'ю': "yu", 'я': "ya",
}

var tables = map[Scheme]map[rune]string{
	BGN: extend(map[rune]string{
		'ж': "j", 'ң': "ng", 'х': "kh", 'ч': "ch", 'ш': "sh", 'щ': "shch",
		'ъ': "ˮ", 'ы': "y", 'ь': "ʼ",
	}),
	Turkic: extend(map[rune]string{
		'ж': "c", 'ң': "ñ", 'х': "h", 'ч': "ç", 'ш': "ş", 'щ': "şç",
		'ъ': "ʺ", 'ы': "ı", 'ь': "ʹ",
	}),
	Passport: extend(map[rune]string{
		'ё': "e", 'ж': "zh", 'й': "i", 'ң': "n", 'ө': "o", 'ү': "u",
		'х': "kh", 'ч': "ch", 'ш': "sh", 'щ': "shch", 'ъ': "ie", 'ы': "y",
		'ь': "", 'ю': "iu", 'я': "ia",
	}),
}

func extend(own map[rune]string) map[rune]string {
	m := make(map[rune]string, len(common)+len(own))
	for k, v := range common {
		m[k] = v
	}
	for k, v := range own {
		m[k] = v
	}
	return m
}

// Pair is one row of a transliteration table.
type Pair struct {
	Cyrillic string `json:"cyrillic"`
	Latin    string `json:"latin"`
}

// Table returns the lower-case letter table of a scheme in alphabet order, or
// nil for an unknown scheme.
func Table(s Scheme) []Pair {
	t := tables[s]
	if t == nil {
		return nil
	}
	out := make([]Pair, 0, len(t))
	for _, r := range Alphabet {
		out = append(out, Pair{string(r), t[r]})
	}
	return out
}

// ToLatin converts Kyrgyz Cyrillic letters to Latin. Everything that is not a
// Kyrgyz Cyrillic letter is kept as is. An unknown scheme is treated as BGN.
func ToLatin(text string, s Scheme) string {
	table, ok := tables[s]
	if !ok {
		s, table = BGN, tables[BGN]
	}
	rs := []rune(norm.NFC.String(text))
	var b strings.Builder
	b.Grow(len(text))
	for i, r := range rs {
		low := unicode.ToLower(r)
		out, ok := table[low]
		if !ok {
			b.WriteRune(r)
			continue
		}
		// Common Turkic writes е as ye where it is pronounced so: at the start
		// of a word, after a vowel and after ъ, ь.
		if s == Turkic && low == 'е' && (i == 0 || !unicode.IsLetter(rs[i-1]) || isCyrVowel(rs[i-1]) || isSign(rs[i-1])) {
			out = "ye"
		}
		if r != low {
			out = upper(out, s, allCaps(rs, i))
		}
		b.WriteString(out)
	}
	return b.String()
}

// allCaps reports whether the capital letter at i belongs to an all-caps run,
// so that Ш gives SH in ШААР and Sh in Шаар.
func allCaps(rs []rune, i int) bool {
	if i+1 < len(rs) && unicode.IsLetter(rs[i+1]) {
		return unicode.IsUpper(rs[i+1])
	}
	return i > 0 && unicode.IsUpper(rs[i-1])
}

func upper(s string, scheme Scheme, all bool) string {
	rs := []rune(s)
	for i, r := range rs {
		if i > 0 && !all {
			break
		}
		if scheme == Turkic && r == 'i' {
			rs[i] = 'İ'
		} else {
			rs[i] = unicode.ToUpper(r)
		}
	}
	return string(rs)
}

func isCyrVowel(r rune) bool {
	return strings.ContainsRune("аеёиоөуүыэюя", unicode.ToLower(r))
}

func isSign(r rune) bool { return strings.ContainsRune("ъьЪЬ", r) }
