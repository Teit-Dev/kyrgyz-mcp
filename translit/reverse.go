package translit

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// ErrNotReversible is returned for schemes that lose too much to be read back.
var ErrNotReversible = errors.New("the passport scheme cannot be converted back to Cyrillic: ө, ү, ң are lost")

// ErrUnknownScheme is returned for a scheme that is not in Schemes.
var ErrUnknownScheme = errors.New("unknown scheme")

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
	// Foreign counts the letters that the scheme does not use: Ch in a Common
	// Turkic text. They are read as in the other schemes where possible. If
	// there are any, the text was probably written in another scheme.
	Foreign int
}

type unit struct {
	latin, cyr string
	alt        []string
}

// Longest units come first.
var units = map[Scheme][]unit{
	BGN: {
		{"shch", "шч", []string{"щ"}}, // башчы is far more frequent than щётка
		{"sh", "ш", []string{"сх"}}, {"ch", "ч", nil}, {"kh", "х", []string{"кх"}},
		{"ts", "ц", []string{"тс"}}, {"ng", "ң", []string{"нг"}},
		{"yo", "ё", []string{"йо"}}, {"yu", "ю", []string{"йу"}}, {"ya", "я", []string{"йа"}},
		{"j", "ж", nil}, {"ˮ", "ъ", nil}, {"ʼ", "ь", nil},
	},
	Turkic: {
		{"şç", "шч", []string{"щ"}},
		{"ts", "ц", []string{"тс"}},
		{"yo", "ё", []string{"йо"}}, {"yu", "ю", []string{"йу"}}, {"ya", "я", []string{"йа"}},
		{"ye", "е", nil},
		{"c", "ж", nil}, {"ç", "ч", nil}, {"ş", "ш", nil}, {"h", "х", nil}, {"ñ", "ң", nil},
		{"ı", "ы", nil}, {"y", "й", nil}, {"ʺ", "ъ", nil}, {"ʹ", "ь", nil},
	},
}

// Letters of the other schemes.
var foreign = map[Scheme][]unit{
	BGN: {
		{"zh", "ж", nil}, {"ç", "ч", nil}, {"ş", "ш", nil}, {"ñ", "ң", nil}, {"ı", "ы", nil},
		{"h", "х", nil}, {"q", "к", nil}, {"w", "в", nil}, {"ğ", "г", nil},
	},
	Turkic: {
		{"shch", "шч", nil}, {"sh", "ш", []string{"сх"}}, {"ch", "ч", nil}, {"zh", "ж", nil}, {"kh", "х", nil},
		{"ğ", "г", nil}, {"j", "ж", nil}, {"q", "к", nil}, {"w", "в", nil},
	},
}

var (
	// The end of forms such as айтса, кетсең, уятсыз: тс there is not ц.
	conditional = regexp.MustCompile(`^ts(([aeoö])(m|k|(ñ|ng)([aeoö]r|[yıi]z)?|(ch|ç)[yıi])?|[yıiuü]z)$`)
	// The end of алганга, заманга: the dative after н is far more frequent than ң.
	dative = regexp.MustCompile(`^[aeiouyöüı]ng[aeoö]$`)
)

var single = map[rune]rune{
	'a': 'а', 'b': 'б', 'v': 'в', 'g': 'г', 'd': 'д', 'z': 'з', 'i': 'и',
	'k': 'к', 'l': 'л', 'm': 'м', 'n': 'н', 'o': 'о', 'ö': 'ө', 'p': 'п',
	'r': 'р', 's': 'с', 't': 'т', 'u': 'у', 'ü': 'ү', 'f': 'ф',
}

// ToCyrillic converts Latin text back to Cyrillic. The result is a best guess:
// no supported scheme keeps every distinction, so each uncertain place is
// reported in Ambiguities. Letters that a scheme does not use are kept.
func ToCyrillic(text string, s Scheme) (Reverse, error) {
	if s == "" {
		s = BGN
	}
	list, ok := units[s]
	if s == Passport {
		return Reverse{}, ErrNotReversible
	} else if !ok {
		return Reverse{}, fmt.Errorf("%w %q", ErrUnknownScheme, s)
	}
	src := []rune(norm.NFC.String(text))
	low := make([]rune, len(src))
	for i, r := range src {
		low[i] = lower(r, s)
	}

	// The marks of Turkic show that sh there is сх: схема, not шема.
	marked := s == Turkic && strings.ContainsAny(string(low), "şçñı")

	var res Reverse
	var out []rune
	emit := func(at, n int, cyr string, alt []string) {
		if unicode.IsUpper(src[at]) {
			r, z := utf8.DecodeRuneInString(cyr)
			rest := cyr[z:]
			if unicode.IsUpper(src[at+n-1]) && (n > 1 || at+1 < len(src) && unicode.IsUpper(src[at+1])) {
				rest = strings.ToUpper(rest)
			}
			cyr = string(unicode.ToUpper(r)) + rest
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
		starts := func(latin string) (int, bool) {
			n := utf8.RuneCountInString(latin)
			return n, i+n <= len(low) && string(low[i:i+n]) == latin
		}
		for _, u := range foreign[s] {
			// Turkic sh is ş in another scheme; BGN has its own sh.
			if n, ok := starts(u.latin); ok && !(marked && n > 1) {
				res.Foreign++
				emit(i, n, u.cyr, u.alt)
				i += n
				continue next
			}
		}
		for _, u := range list {
			n, ok := starts(u.latin)
			if !ok {
				continue
			}
			end := i + n
			for end < len(low) && unicode.IsLetter(low[end]) {
				end++
			}
			switch {
			case u.latin == "ts" && !start && conditional.MatchString(string(low[i:end])) && low[i-1] != 'i':
				emit(i, n, "тс", []string{"ц"}) // айтса, but таблица
			case u.latin == "ng" && i+n+1 == end && !start && dative.MatchString(string(low[i-1:end])) && string(low[max(0, i-2):i]) != "je":
				emit(i, n, "нг", []string{"ң"}) // алганга
			case u.latin == "ng" && end-i > 3 && strings.ContainsRune("aeoö", low[i+2]) && low[i+3] == 'n':
				emit(i, n, "нг", []string{"ң"}) // алынган
			case start && u.cyr == "шч":
				emit(i, n, "щ", []string{"шч"}) // Щербаков
			case s == Turkic && u.latin == "y" && !afterVowel && !(end-i > 1 && strings.ContainsRune("aeıioöuü", low[i+1])):
				res.Foreign++
				emit(i, n, "ы", nil) // Kyrgyzstan is not Turkic: й needs a vowel beside it
			default:
				emit(i, n, u.cyr, u.alt)
			}
			i = i + n
			continue next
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
			case i+1 < len(low) && low[i+1] == 'e' && !start && !afterVowel:
				emit(i, 2, "ээ", []string{"ее"}) // кечээ
				i++
			case start && s == Turkic:
				emit(i, 1, "э", nil)
			case afterVowel && low[i-1] == 'i':
				emit(i, 1, "е", []string{"э"}) // касиет
			case start || afterVowel:
				emit(i, 1, "э", []string{"е"})
			default:
				emit(i, 1, "е", nil)
			}
		case single[r] != 0:
			emit(i, 1, string(single[r]), nil)
		default:
			if unicode.Is(unicode.Latin, r) {
				res.Foreign++
			}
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
