// Package numwords spells numbers in Kyrgyz.
package numwords

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Max is the largest supported absolute value.
const Max = 999_999_999_999_999

// Errors returned for unusable input.
var (
	ErrRange  = errors.New("number is out of range: at most 999 999 999 999 999 is supported")
	ErrSyntax = errors.New("not a number: expected digits with an optional minus sign and decimal part")
	// ErrAmbiguous: "1,500" is one and a half in one country and one thousand
	// five hundred in another. In a contract the difference is too big to guess.
	ErrAmbiguous = errors.New("three digits after a comma or a dot may be thousands or decimals: write 1500 or 1 500 for thousands, 1.5 or 1.5000 for decimals")
)

// Options changes the wording. The zero value is the full form used in
// documents: 1500 is "бир миң беш жүз".
type Options struct {
	// OmitOne gives the everyday form without "бир" before жүз and before a
	// leading миң: 1500 is "миң беш жүз", 100 is "жүз".
	OmitOne bool
}

var ones = []string{"", "бир", "эки", "үч", "төрт", "беш", "алты", "жети", "сегиз", "тогуз"}
var tens = []string{"", "он", "жыйырма", "отуз", "кырк", "элүү", "алтымыш", "жетимиш", "сексен", "токсон"}

var scales = []struct {
	value int64
	word  string
}{
	{1_000_000_000_000, "триллион"},
	{1_000_000_000, "миллиард"},
	{1_000_000, "миллион"},
	{1_000, "миң"},
}

var ordinals = map[string]string{
	"нөл": "нөлүнчү", "бир": "биринчи", "эки": "экинчи", "үч": "үчүнчү",
	"төрт": "төртүнчү", "беш": "бешинчи", "алты": "алтынчы", "жети": "жетинчи",
	"сегиз": "сегизинчи", "тогуз": "тогузунчу", "он": "онунчу",
	"жыйырма": "жыйырманчы", "отуз": "отузунчу", "кырк": "кыркынчы",
	"элүү": "элүүнчү", "алтымыш": "алтымышынчы", "жетимиш": "жетимишинчи",
	"сексен": "сексенинчи", "токсон": "токсонунчу", "жүз": "жүзүнчү",
	"миң": "миңинчи", "миллион": "миллионунчу", "миллиард": "миллиардынчы",
	"триллион": "триллионунчу",
}

// Cardinal spells n: 1500 is "бир миң беш жүз".
func Cardinal(n int64, o Options) (string, error) {
	if n > Max || n < -Max {
		return "", ErrRange
	}
	if n == 0 {
		return "нөл", nil
	}
	var w []string
	if n < 0 {
		w = append(w, "минус")
		n = -n
	}
	first := true
	for _, s := range scales {
		if g := n / s.value; g > 0 {
			if !(g == 1 && s.value == 1000 && first && o.OmitOne) {
				w = append(w, below1000(int(g), o.OmitOne)...)
			}
			w = append(w, s.word)
			n %= s.value
			first = false
		}
	}
	w = append(w, below1000(int(n), o.OmitOne)...)
	return strings.Join(w, " "), nil
}

func below1000(n int, omitOne bool) []string {
	var w []string
	if h := n / 100; h > 0 {
		if h > 1 || !omitOne {
			w = append(w, ones[h])
		}
		w = append(w, "жүз")
	}
	if t := n / 10 % 10; t > 0 {
		w = append(w, tens[t])
	}
	if u := n % 10; u > 0 {
		w = append(w, ones[u])
	}
	return w
}

// Ordinal spells n as an ordinal: 21 is "жыйырма биринчи". Round 100, 1000
// and so on have no leading "бир": "жүзүнчү", "миңинчи".
func Ordinal(n int64, o Options) (string, error) {
	if n < 0 {
		return "", errors.New("an ordinal number cannot be negative")
	}
	s, err := Cardinal(n, o)
	if err != nil {
		return "", err
	}
	w := strings.Fields(s)
	last := len(w) - 1
	w[last] = ordinals[w[last]]
	if len(w) == 2 && w[0] == "бир" {
		w = w[1:]
	}
	return strings.Join(w, " "), nil
}

// Decimal is an exact decimal number. Floats are avoided on purpose: money
// must not depend on binary rounding.
type Decimal struct {
	Negative bool
	Int      int64
	Frac     string // digits after the separator, may be empty
}

// ParseDecimal reads "1500", "-7", "1 500,25" or "1500.25". Spaces group
// digits; both a comma and a dot separate the fraction. "1,500" gives
// ErrAmbiguous.
func ParseDecimal(s string) (Decimal, error) {
	var d Decimal
	s = strings.TrimSpace(s)
	for _, p := range []string{"-", "−"} {
		if rest, ok := strings.CutPrefix(s, p); ok {
			d.Negative, s = true, rest
			break
		}
	}
	whole := s
	if i := strings.IndexAny(s, ".,"); i >= 0 {
		whole, d.Frac = s[:i], s[i+1:]
		if d.Frac == "" || !digits(d.Frac) {
			return Decimal{}, ErrSyntax
		}
	}
	if len(d.Frac) == 3 && len(whole) <= 3 && strings.Trim(whole, "0") != "" {
		return Decimal{}, ErrAmbiguous
	}
	groups := strings.FieldsFunc(whole, func(r rune) bool { return r == ' ' || r == '\u00a0' || r == '\u202f' })
	for i, g := range groups {
		if !digits(g) || i > 0 && len(g) != 3 || len(groups) > 1 && len(g) > 3 {
			return Decimal{}, ErrSyntax
		}
	}
	whole = strings.TrimLeft(strings.Join(groups, ""), "0")
	if len(groups) == 0 {
		return Decimal{}, ErrSyntax
	}
	if len(whole) > 15 {
		return Decimal{}, ErrRange
	}
	if whole != "" {
		n, err := strconv.ParseInt(whole, 10, 64)
		if err != nil {
			return Decimal{}, ErrSyntax
		}
		d.Int = n
	}
	if d.Int == 0 && strings.Trim(d.Frac, "0") == "" {
		d.Negative = false
	}
	return d, nil
}

func digits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

var fractions = []string{"", "ондон", "жүздөн", "миңден"}

// Spell spells a decimal number: "3,5" is "үч бүтүн ондон беш".
// At most three decimal places are supported.
func (d Decimal) Spell(o Options) (string, error) {
	if !d.valid() {
		return "", ErrSyntax
	}
	s, err := Cardinal(d.Int, o)
	if err != nil {
		return "", err
	}
	if frac := strings.TrimRight(d.Frac, "0"); frac != "" {
		if len(frac) >= len(fractions) {
			return "", errors.New("at most 3 decimal places are supported")
		}
		n, _ := strconv.ParseInt(frac, 10, 64)
		f, _ := Cardinal(n, o)
		s += " бүтүн " + fractions[len(frac)] + " " + f
	}
	return d.sign() + s, nil
}

// Money spells an amount in som and tyiyn. Tyiyn are named only when the
// input has a decimal part: "1500" has none, "1500.00" has "нөл тыйын".
func (d Decimal) Money(o Options) (string, error) {
	if !d.valid() {
		return "", ErrSyntax
	}
	som, err := Cardinal(d.Int, o)
	if err != nil {
		return "", err
	}
	s := d.sign() + som + " сом"
	if d.Frac == "" {
		return s, nil
	}
	if len(d.Frac) > 2 && strings.Trim(d.Frac[2:], "0") != "" {
		return "", fmt.Errorf("an amount has at most 2 decimal places, got %d", len(d.Frac))
	}
	n, _ := strconv.ParseInt((d.Frac + "0")[:2], 10, 64)
	t, _ := Cardinal(n, o)
	return s + " " + t + " тыйын", nil
}

// valid guards against a Decimal that was not made by ParseDecimal.
func (d Decimal) valid() bool { return d.Int >= 0 && (d.Frac == "" || digits(d.Frac)) }

func (d Decimal) sign() string {
	if d.Negative {
		return "минус "
	}
	return ""
}
