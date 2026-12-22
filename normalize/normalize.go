// Package normalize cleans Kyrgyz text: Unicode form, look-alike letters from
// other alphabets, invisible characters, apostrophes and spaces.
package normalize

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Rule names a kind of correction.
type Rule string

// Rules in the order they are applied.
const (
	Unicode    Rule = "unicode_nfc"
	Invisible  Rule = "invisible"
	Variant    Rule = "variant_letter"
	Homoglyph  Rule = "latin_lookalike"
	Apostrophe Rule = "apostrophe"
	Space      Rule = "space"
)

// Change is one kind of correction made to one fragment.
type Change struct {
	Rule   Rule   `json:"rule"`
	Before string `json:"before,omitempty"`
	After  string `json:"after,omitempty"`
	Count  int    `json:"count"`
}

// Result is the cleaned text and what was changed.
type Result struct {
	Text    string
	Changes []Change
}

// Letters of other Cyrillic alphabets, and one IPA letter, that are typed or
// scanned in place of ө, ү, ң.
var variants = map[rune]rune{
	'ѳ': 'ө', 'Ѳ': 'Ө', 'ӧ': 'ө', 'Ӧ': 'Ө', 'ɵ': 'ө', 'Ɵ': 'Ө',
	'ӱ': 'ү', 'Ӱ': 'Ү', 'ҥ': 'ң', 'Ҥ': 'Ң', 'ӊ': 'ң', 'Ӊ': 'Ң', 'ӈ': 'ң', 'Ӈ': 'Ң',
}

// Latin letters that look like Cyrillic ones, or are used instead of ө, ү, ң.
var lookalikes = map[rune]rune{
	'a': 'а', 'c': 'с', 'e': 'е', 'k': 'к', 'o': 'о', 'p': 'р', 'x': 'х', 'y': 'у',
	'A': 'А', 'B': 'В', 'C': 'С', 'E': 'Е', 'H': 'Н', 'K': 'К', 'M': 'М',
	'O': 'О', 'P': 'Р', 'T': 'Т', 'X': 'Х', 'Y': 'У',
	'ö': 'ө', 'Ö': 'Ө', 'ü': 'ү', 'Ü': 'Ү', 'ŋ': 'ң', 'Ŋ': 'Ң',
}

var (
	spaces      = regexp.MustCompile(`[\t\p{Zs}]+`)
	aroundBreak = regexp.MustCompile(` ?\n ?`)
	beforePunct = regexp.MustCompile(` ([,.;:!?]+)( |\n|$)`)
)

// Text cleans s. Purely Latin words and names with a Cyrillic ending, such as
// "iPhoneго" or "HPге", are left alone.
func Text(s string) Result {
	var c collector

	if n := norm.NFC.String(s); n != s {
		c.add(Unicode, "", "")
		s = n
	}

	removed := 0
	s = strings.Map(func(r rune) rune {
		switch r {
		case '\u00ad', '\u200b', '\u200c', '\u200e', '\u200f', '\u2060', '\ufeff':
			removed++
			return -1
		}
		return r
	}, s)
	c.addN(Invisible, "", "", removed)

	s = c.words(s)
	s = c.apostrophes(s)

	t := strings.ReplaceAll(s, "\r\n", "\n")
	t = spaces.ReplaceAllString(t, " ")
	t = aroundBreak.ReplaceAllString(t, "\n")
	for t = strings.TrimSpace(t); ; { // "a ! ?" needs more than one pass
		u := strings.TrimSpace(beforePunct.ReplaceAllString(t, "$1$2"))
		if u == t {
			break
		}
		t = u
	}
	if t != s {
		c.add(Space, "", "")
	}
	return Result{t, c.list}
}

type collector struct{ list []Change }

func (c *collector) add(r Rule, before, after string) { c.addN(r, before, after, 1) }

func (c *collector) addN(r Rule, before, after string, n int) {
	if n == 0 {
		return
	}
	for i := range c.list {
		if x := &c.list[i]; x.Rule == r && x.Before == before && x.After == after {
			x.Count += n
			return
		}
	}
	c.list = append(c.list, Change{r, before, after, n})
}

// words fixes letters inside each run of letters.
func (c *collector) words(s string) string {
	rs := []rune(s)
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(rs); {
		if !unicode.IsLetter(rs[i]) {
			b.WriteRune(rs[i])
			i++
			continue
		}
		j := i
		for j < len(rs) && unicode.IsLetter(rs[j]) {
			j++
		}
		w := string(rs[i:j])
		if f := replace(w, variants); f != w {
			c.add(Variant, w, f)
			w = f
		}
		if f := fixLookalikes(w); f != w {
			c.add(Homoglyph, w, f)
			w = f
		}
		b.WriteString(w)
		i = j
	}
	return b.String()
}

func replace(w string, m map[rune]rune) string {
	return strings.Map(func(r rune) rune {
		if to, ok := m[r]; ok {
			return to
		}
		return r
	}, w)
}

func fixLookalikes(w string) string {
	rs := []rune(w)
	latin, cyrillic, prefix := 0, 0, 0
	for _, r := range rs {
		switch {
		case unicode.Is(unicode.Cyrillic, r):
			cyrillic++
		case lookalikes[r] != 0:
			latin++
			if cyrillic == 0 {
				prefix++
			}
		default:
			return w // a letter with no Cyrillic twin: a real foreign word
		}
	}
	if latin == 0 || cyrillic == 0 {
		return w
	}
	// Two or more Latin capitals followed by a lower-case Cyrillic ending are
	// an abbreviation with a Kyrgyz suffix: "CEOго".
	if prefix == latin && prefix >= 2 {
		caps := true
		for _, r := range rs[:prefix] {
			caps = caps && unicode.IsUpper(r)
		}
		if caps && unicode.IsLower(rs[prefix]) {
			return w
		}
	}
	return replace(w, lookalikes)
}

func (c *collector) apostrophes(s string) string {
	rs := []rune(s)
	n := 0
	for i := 1; i < len(rs)-1; i++ {
		if strings.ContainsRune("’‘ʼʻ`´", rs[i]) && unicode.IsLetter(rs[i-1]) && unicode.IsLetter(rs[i+1]) {
			rs[i] = '\''
			n++
		}
	}
	c.addN(Apostrophe, "", "", n)
	return string(rs)
}
