package translit

import (
	"errors"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// ErrNotReversible is returned for schemes that lose too much to be read back.
var ErrNotReversible = errors.New("the passport scheme cannot be converted back to Cyrillic: ө, ү, ң are lost")

// Ambiguity is a place where the Latin text has more than one reading.
type Ambiguity struct {
	Latin        string   `json:"latin"`
	Position     int      `json:"position" jsonschema:"0-based character offset in the input after NFC"`
	Chosen       string   `json:"chosen"`
	Alternatives []string `json:"alternatives"`
}

// Reverse is the result of ToCyrillic.
type Reverse struct {
	Text        string
	Ambiguities []Ambiguity
}

type unit struct {
	latin, cyr string
	alt        []string
}

// Longest units come first.
var units = map[Scheme][]unit{
	BGN: {
		{"shch", "щ", []string{"шч"}},
		{"sh", "ш", []string{"сх"}}, {"ch", "ч", nil}, {"kh", "х", []string{"кх"}},
		{"ts", "ц", []string{"тс"}}, {"ng", "ң", []string{"нг"}},
		{"yo", "ё", []string{"йо"}}, {"yu", "ю", []string{"йу"}}, {"ya", "я", []string{"йа"}},
		{"j", "ж", nil}, {"ˮ", "ъ", nil}, {"ʼ", "ь", nil},
	},
	Turkic: {
		{"şç", "щ", []string{"шч"}},
		{"ts", "ц", []string{"тс"}},
		{"yo", "ё", []string{"йо"}}, {"yu", "ю", []string{"йу"}}, {"ya", "я", []string{"йа"}},
		{"ye", "е", nil},
		{"c", "ж", nil}, {"ç", "ч", nil}, {"ş", "ш", nil}, {"h", "х", nil}, {"ñ", "ң", nil},
		{"ı", "ы", nil}, {"y", "й", nil}, {"ʺ", "ъ", nil}, {"ʹ", "ь", nil},
	},
}

var single = map[rune]rune{
	'a': 'а', 'b': 'б', 'v': 'в', 'g': 'г', 'd': 'д', 'z': 'з', 'i': 'и',
	'k': 'к', 'l': 'л', 'm': 'м', 'n': 'н', 'o': 'о', 'ö': 'ө', 'p': 'п',
	'r': 'р', 's': 'с', 't': 'т', 'u': 'у', 'ü': 'ү', 'f': 'ф',
}

// ToCyrillic converts Latin text back to Cyrillic. The result is a best guess:
// no supported scheme keeps every distinction, so each uncertain place is
// reported in Ambiguities. Letters that a scheme does not use are kept.
func ToCyrillic(text string, s Scheme) (Reverse, error) {
	list, ok := units[s]
	if !ok {
		return Reverse{}, ErrNotReversible
	}
	src := []rune(norm.NFC.String(text))
	low := make([]rune, len(src))
	for i, r := range src {
		low[i] = lower(r, s)
	}

	var res Reverse
	var out []rune
	emit := func(at, n int, cyr string, alt []string) {
		if unicode.IsUpper(src[at]) {
			cyr = strings.ToUpper(cyr)
		}
		if len(alt) > 0 {
			res.Ambiguities = append(res.Ambiguities, Ambiguity{string(src[at : at+n]), at, cyr, alt})
		}
		out = append(out, []rune(cyr)...)
	}

next:
	for i := 0; i < len(src); {
		start := i == 0 || !unicode.IsLetter(src[i-1])
		afterVowel := len(out) > 0 && !start && isCyrVowel(out[len(out)-1])
		for _, u := range list {
			n := len([]rune(u.latin))
			if i+n <= len(low) && string(low[i:i+n]) == u.latin {
				emit(i, n, u.cyr, u.alt)
				i += n
				continue next
			}
		}
		switch r := low[i]; {
		case r == 'y': // BGN only: й or ы
			nextVowel := i+1 < len(low) && strings.ContainsRune("eiöü", low[i+1])
			if afterVowel || start && nextVowel {
				emit(i, 1, "й", []string{"ы"})
			} else {
				emit(i, 1, "ы", []string{"й"})
			}
		case r == 'e':
			switch {
			case start && s == Turkic:
				emit(i, 1, "э", nil)
			case start || afterVowel:
				emit(i, 1, "э", []string{"е"})
			default:
				emit(i, 1, "е", nil)
			}
		case single[r] != 0:
			emit(i, 1, string(single[r]), nil)
		default:
			out = append(out, src[i])
		}
		i++
	}
	res.Text = string(out)
	return res, nil
}

func lower(r rune, s Scheme) rune {
	if s == Turkic {
		switch r {
		case 'I':
			return 'ı'
		case 'İ':
			return 'i'
		}
	}
	return unicode.ToLower(r)
}
