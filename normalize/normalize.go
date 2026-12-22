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
	Invisible  Rule = "invisible"
	Unicode    Rule = "unicode_nfc"
	Stress     Rule = "stress_mark"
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
	aroundBreak = regexp.MustCompile(` *\n`)
	beforePunct = regexp.MustCompile(` ([,.;:!?]+)( |\n|$)`)
	gluedPunct  = regexp.MustCompile(`(\p{L}) ([,;!?])(\p{L})`)
	indent      = regexp.MustCompile(`(?m)^[\t\p{Zs}]+`)
)

// Text cleans s. Purely Latin words and names with a Cyrillic ending, such as
// "iPhoneго" or "HPге", are left alone.
func Text(s string) Result {
	var c collector
	for { // a correction may make room for another one; almost always one pass
		t := c.pass(s)
		if t == s {
			return Result{t, c.list}
		}
		s = t
	}
}

func (c *collector) pass(s string) string {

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

	if n := norm.NFC.String(s); n != s {
		c.add(Unicode, "", "")
		s = n
	}
	s = c.stress(s)

	s = c.words(s)
	s = c.apostrophes(s)

	t := strings.ReplaceAll(s, "\r\n", "\n")
	// Leading spaces are the structure of a list, they stay.
	var b strings.Builder
	for i, line := range strings.Split(t, "\n") {
		if i > 0 {
			b.WriteByte('\n')
		}
		lead := indent.FindString(line)
		b.WriteString(lead)
		b.WriteString(spaces.ReplaceAllString(line[len(lead):], " "))
	}
	t = trimLines(b.String())
	for { // "a ! ?" needs more than one pass
		u := trimLines(beforePunct.ReplaceAllString(gluedPunct.ReplaceAllString(t, "$1$2 $3"), "$1$2"))
		if u == t {
			break
		}
		t = u
	}
	if t != s {
		c.add(Space, "", "")
	}
	return t
}

// trimLines keeps the indent of the first line when others are indented too.
func trimLines(s string) string {
	s = strings.TrimRight(aroundBreak.ReplaceAllString(s, "\n"), " \n")
	s = strings.TrimLeft(s, "\n")
	t := strings.TrimSpace(s)
	if len(indent.FindAllString(s, 2)) == 2 {
		return strings.TrimRightFunc(s, unicode.IsSpace)
	}
	return t
}

type collector struct {
	list []Change
	at   map[Change]int // place in the list, by the change without its count
}

func (c *collector) add(r Rule, before, after string) { c.addN(r, before, after, 1) }

func (c *collector) addN(r Rule, before, after string, n int) {
	if n == 0 {
		return
	}
	k := Change{r, before, after, 0}
	if i, ok := c.at[k]; ok {
		c.list[i].Count += n
		return
	}
	if c.at == nil {
		c.at = map[Change]int{}
	}
	c.at[k] = len(c.list)
	c.list = append(c.list, Change{r, before, after, n})
}

// stress removes the stress marks of dictionaries and textbooks: кита́п.
func (c *collector) stress(s string) string {
	t, n := StripStress(s)
	c.addN(Stress, "", "", n)
	return t
}

// StripStress removes accents over Cyrillic letters from a text in NFC and
// returns their number.
func StripStress(s string) (string, int) {
	if !strings.ContainsAny(s, "\u0300\u0301ѐЀѝЍ") {
		return s, 0
	}
	n := 0
	var b strings.Builder
	var last rune
	for _, r := range s {
		switch {
		case (r == '\u0300' || r == '\u0301') && unicode.Is(unicode.Cyrillic, last):
			n++
			continue
		case plain[r] != 0:
			r = plain[r]
			n++
		}
		b.WriteRune(r)
		last = r
	}
	return b.String(), n
}

// Letters that Unicode composes with an accent.
var plain = map[rune]rune{'ѐ': 'е', 'Ѐ': 'Е', 'ѝ': 'и', 'Ѝ': 'И'}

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
