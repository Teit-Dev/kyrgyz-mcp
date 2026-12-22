package morph

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Transducer is a finite-state transducer read from the AT&T text format,
// which HFST and lttoolbox can both write. It is safe for concurrent use.
type Transducer struct {
	arcs    []arc   // sorted by state, then by input symbol
	first   []int32 // arcs of state s are arcs[first[s]:first[s+1]]
	final   []bool
	symbols []string // symbols[0] is epsilon
	ids     map[string]int32
}

type arc struct{ in, out, to int32 }

const (
	epsilon = 0
	unknown = -1

	maxStates  = 1 << 22
	maxSteps   = 200_000 // work limit of one lookup
	maxResults = 200
)

// ReadTransducer parses the AT&T format: "from to input output [weight]" for
// an arc and "state [weight]" for a final state, separated by tabs. Weights
// are ignored.
func ReadTransducer(r io.Reader) (*Transducer, error) {
	t := &Transducer{symbols: []string{""}, ids: map[string]int32{"": epsilon, "@0@": epsilon, "@_EPSILON_SYMBOL_@": epsilon}}
	type raw struct {
		from int32
		arc
	}
	var all []raw
	var finals []int32
	states := int32(0)
	state := func(s string) (int32, error) {
		n, err := strconv.ParseInt(s, 10, 32)
		if err != nil || n < 0 || n >= maxStates {
			return 0, fmt.Errorf("bad state %q", s)
		}
		states = max(states, int32(n)+1)
		return int32(n), nil
	}

	sc := bufio.NewScanner(r)
	for line := 1; sc.Scan(); line++ {
		f := strings.Split(sc.Text(), "\t")
		from, err := state(f[0])
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if len(f) <= 2 {
			finals = append(finals, from)
			continue
		}
		if len(f) < 4 {
			return nil, fmt.Errorf("line %d: %d fields", line, len(f))
		}
		to, err := state(f[1])
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		all = append(all, raw{from, arc{t.symbol(f[2]), t.symbol(f[3]), to}})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(all) == 0 || len(finals) == 0 {
		return nil, errors.New("the transducer is empty")
	}

	sort.SliceStable(all, func(i, j int) bool {
		a, b := all[i], all[j]
		return a.from < b.from || a.from == b.from && a.in < b.in
	})
	t.final = make([]bool, states)
	for _, s := range finals {
		t.final[s] = true
	}
	t.arcs = make([]arc, len(all))
	t.first = make([]int32, states+1)
	for i, a := range all {
		t.arcs[i] = a.arc
		t.first[a.from+1]++
	}
	for s := range states {
		t.first[s+1] += t.first[s]
	}
	return t, nil
}

func (t *Transducer) symbol(s string) int32 {
	if s == "@_SPACE_@" {
		s = " "
	}
	if id, ok := t.ids[s]; ok {
		return id
	}
	id := int32(len(t.symbols))
	t.symbols = append(t.symbols, s)
	t.ids[s] = id
	return id
}

// tokens splits the input into symbols: "<...>" is one tag, everything else is
// one symbol per character.
func (t *Transducer) tokens(s string) []int32 {
	out := make([]int32, 0, len(s))
	for len(s) > 0 {
		n := 0
		if s[0] == '<' {
			if end := strings.IndexByte(s, '>'); end > 0 {
				if _, ok := t.ids[s[:end+1]]; ok {
					n = end + 1
				}
			}
		}
		if n == 0 {
			_, n = utf8.DecodeRuneInString(s)
		}
		id, ok := t.ids[s[:n]]
		if !ok {
			id = unknown
		}
		out = append(out, id)
		s = s[n:]
	}
	return out
}

// Lookup returns every distinct output for the input, sorted.
func (t *Transducer) Lookup(input string) []string {
	return t.lookup(input, maxResults)
}

// Accepts reports whether the input has any output.
func (t *Transducer) Accepts(input string) bool {
	return len(t.lookup(input, 1)) > 0
}

func (t *Transducer) lookup(input string, limit int) []string {
	in := t.tokens(input)
	for _, id := range in {
		if id == unknown {
			return nil
		}
	}
	found := map[string]bool{}
	steps := 0
	var out []int32
	// idle counts epsilon moves since the last consumed symbol: it stops
	// epsilon loops.
	var walk func(state int32, pos, idle int)
	walk = func(state int32, pos, idle int) {
		if steps++; steps > maxSteps || len(found) >= limit {
			return
		}
		if pos == len(in) && t.final[state] {
			var b strings.Builder
			for _, id := range out {
				b.WriteString(t.symbols[id])
			}
			found[b.String()] = true
		}
		arcs := t.arcs[t.first[state]:t.first[state+1]]
		if idle < 64 {
			for _, a := range arcs {
				if a.in != epsilon {
					break
				}
				out = append(out, a.out)
				walk(a.to, pos, idle+1)
				out = out[:len(out)-1]
			}
		}
		if pos == len(in) {
			return
		}
		want := in[pos]
		for i := sort.Search(len(arcs), func(i int) bool { return arcs[i].in >= want }); i < len(arcs) && arcs[i].in == want; i++ {
			out = append(out, arcs[i].out)
			walk(arcs[i].to, pos+1, 0)
			out = out[:len(out)-1]
		}
	}
	walk(0, 0, 0)
	res := make([]string, 0, len(found))
	for s := range found {
		res = append(res, s)
	}
	sort.Strings(res)
	return res
}
