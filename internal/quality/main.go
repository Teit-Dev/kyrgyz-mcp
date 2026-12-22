// Command quality measures the figures of the README.
//
//	go run ./internal/quality -freq freq.tsv tuecl.conllu ktmu.conllu...
//
// freq.tsv has a lower-case word and its count in each line; the treebanks are
// https://github.com/UniversalDependencies/UD_Kyrgyz-TueCL and UD_Kyrgyz-KTMU.
// The language data must be installed.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Teit-Dev/kyrgyz-mcp/internal/data"
	"github.com/Teit-Dev/kyrgyz-mcp/morph"
	"github.com/Teit-Dev/kyrgyz-mcp/spell"
	"github.com/Teit-Dev/kyrgyz-mcp/wordfreq"
)

func main() {
	freq := flag.String("freq", "", "word counts of the corpus")
	flag.Parse()
	dir, err := data.DefaultDir()
	check(err)
	m, err := (&data.Store{Dir: dir}).Morphology()
	check(err)
	c := spell.Checker{Known: m.Known, Rank: wordfreq.Rank}
	var words []string
	if *freq != "" {
		words = web(*freq, m)
	}
	for _, path := range flag.Args() {
		treebank(path, m, c)
	}
	if len(words) > 0 {
		letters(words, m, c)
		typos(words, m, c)
	}
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func lines(path string, f func(string)) {
	r, err := os.Open(path)
	check(err)
	defer r.Close()
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		f(sc.Text())
	}
	check(sc.Err())
}

func percent(a, b int) float64 { return 100 * float64(a) / float64(max(b, 1)) }

func cyrillic(w string) bool {
	return !strings.ContainsFunc(w, func(r rune) bool { return !unicode.Is(unicode.Cyrillic, r) && r != '-' })
}

// web returns frequent known words for the other tests. The counts are in lower
// case, so names and abbreviations are looked up with capitals too.
func web(path string, m *morph.Morphology) (frequent []string) {
	total, known := 0, 0
	lines(path, func(l string) {
		p := strings.Split(l, "\t")
		n, err := strconv.Atoi(p[1])
		check(err)
		total += n
		r, z := utf8.DecodeRuneInString(p[0])
		switch {
		case m.Known(p[0]):
			known += n
			if r := wordfreq.Rank(p[0]); r > 0 && r <= 20_000 && cyrillic(p[0]) {
				frequent = append(frequent, p[0])
			}
		case m.Known(string(unicode.ToUpper(r)) + p[0][z:]), m.Known(strings.ToUpper(p[0])):
			known += n
		}
	})
	fmt.Printf("web: %.1f%% of %d words known\n", percent(known, total), total)
	return frequent
}

func treebank(path string, m *morph.Morphology, c spell.Checker) {
	words, known, single, lemma, errors := 0, 0, 0, 0, 0
	first, skip := true, 0
	lines(path, func(l string) {
		if l == "" {
			first, skip = true, 0
			return
		}
		p := strings.Split(l, "\t")
		if l[0] == '#' || strings.Contains(p[0], ".") {
			return
		}
		_, to, split := strings.Cut(p[0], "-")
		if split { // one written word, annotated as several
			skip, _ = strconv.Atoi(to)
		} else if id, _ := strconv.Atoi(p[0]); id <= skip {
			return
		}
		w := p[1]
		if p[3] == "PUNCT" || !cyrillic(w) || utf8.RuneCountInString(w) < 2 {
			return
		}
		words++
		text := w
		if !first {
			text = "а " + w // a capital letter inside a sentence is a name
		}
		first = false
		issues, _ := c.Check(text, 1)
		for _, i := range issues {
			if i.Status == spell.Error {
				errors++
			}
		}
		readings := m.Analyse(w)
		if len(readings) == 0 {
			return
		}
		known++
		if split {
			return
		}
		single++
		for _, a := range readings {
			if strings.EqualFold(a.Lemma, p[2]) {
				lemma++
				break
			}
		}
	})
	fmt.Printf("%s: %.1f%% of %d words known, right lemma for %.1f%%, reported as errors %.1f%%\n",
		path, percent(known, words), words, percent(lemma, single), percent(errors, words))
}

// letters types о, у, н instead of ө, ү, ң.
func letters(words []string, m *morph.Morphology, c spell.Checker) {
	plain := strings.NewReplacer("ө", "о", "ү", "у", "ң", "н")
	tried, right, other, noted := 0, 0, 0, 0
	for _, w := range words {
		typed := plain.Replace(w)
		if typed == w {
			continue
		}
		issues, _ := c.Check(typed, 1)
		first := len(issues) > 0 && len(issues[0].Suggestions) > 0 && issues[0].Suggestions[0].Word == w
		switch {
		case m.Known(typed):
			other++
			if first {
				noted++
			}
		case first:
			right++
			fallthrough
		default:
			tried++
		}
	}
	fmt.Printf("ө, ү, ң: first suggestion right for %.1f%% of %d; %d became other words, %d of them noted\n", percent(right, tried), tried, other, noted)
}

// typos makes one random mistake in a random word.
func typos(words []string, m *morph.Morphology, c spell.Checker) {
	r := rand.New(rand.NewSource(1))
	abc := []rune("абвгдежзийклмнңоөпрстуүхчшыэюя")
	tried, first, five, real := 0, 0, 0, 0
	for tried < 10_000 {
		w := words[r.Intn(len(words))]
		x := []rune(w)
		i := r.Intn(len(x))
		switch r.Intn(4) {
		case 0:
			x = append(x[:i:i], x[i+1:]...)
		case 1:
			x = append(x[:i:i], append([]rune{abc[r.Intn(len(abc))]}, x[i:]...)...)
		case 2:
			x[i] = abc[r.Intn(len(abc))]
		default:
			j := (i + 1) % len(x)
			x[i], x[j] = x[j], x[i]
		}
		if string(x) == w || len(x) < 2 {
			continue
		}
		if m.Known(string(x)) {
			real++
			continue
		}
		tried++
		issues, _ := c.Check(string(x), 5)
		if len(issues) == 0 {
			continue
		}
		for place, s := range issues[0].Suggestions {
			if s.Word == w {
				five++
				if place == 0 {
					first++
				}
			}
		}
	}
	fmt.Printf("one typo: first suggestion right for %.1f%%, among five %.1f%%; %.1f%% became other words\n",
		percent(first, tried), percent(five, tried), percent(real, tried+real))
}
