package morph

import (
	"reflect"
	"strings"
	"testing"
)

// A tiny transducer: китеп<n><nom>, китеп<n><dat>, with an epsilon loop that
// must not hang the lookup.
const toy = "0\t1\tк\tк\t0.0\n1\t2\tи\tи\n2\t3\tт\tт\n3\t4\tе\tе\n4\t5\tп\tп\n" +
	"5\t6\t@0@\t<n>\n6\t7\t@0@\t<nom>\n6\t8\tк\t<dat>\n8\t7\tе\t@0@\n7\t7\t@0@\t@0@\n7\t0.0\n"

func toyTransducer(t *testing.T) *Transducer {
	t.Helper()
	x, err := ReadTransducer(strings.NewReader(toy))
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestLookup(t *testing.T) {
	x := toyTransducer(t)
	for in, want := range map[string][]string{
		"китеп": {"китеп<n><nom>"}, "китепке": {"китеп<n><dat>"},
		"кит": {}, "": {}, "book": nil,
	} {
		if got := x.Lookup(in); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
	if !x.Accepts("китеп") || x.Accepts("китепк") {
		t.Error("Accepts is wrong")
	}
}

func TestReadErrors(t *testing.T) {
	for _, in := range []string{"", "x\t1\tа\tа\n", "0\t1\tа\n", "0\t1\tа\tа\n", "0\t-1\tа\tа\n1\n", "0\t99999999999\tа\tа\n1\n"} {
		if _, err := ReadTransducer(strings.NewReader(in)); err == nil {
			t.Errorf("%q: want an error", in)
		}
	}
}

func TestAnalyseToy(t *testing.T) {
	x := toyTransducer(t)
	m := New(x, x)
	a := m.Analyse("КИТЕПКЕ")
	if len(a) != 1 || a[0].Lemma != "китеп" || a[0].Case != "dative" || a[0].Number != "singular" || a[0].Ending != "ке" {
		t.Errorf("got %+v", a)
	}
	if m.Analyse("дептер") != nil || m.Analyse("") != nil {
		t.Error("an unknown word has readings")
	}
}

func FuzzLookup(f *testing.F) {
	x, err := ReadTransducer(strings.NewReader(toy))
	if err != nil {
		f.Fatal(err)
	}
	f.Add("китеп<n>")
	f.Fuzz(func(_ *testing.T, in string) { New(x, x).Analyse(in) })
}
