package numwords

import (
	"encoding/csv"
	"errors"
	"os"
	"strconv"
	"testing"
)

// The reference sets are plain TSV files so that a native speaker can review
// them without reading Go.
func readTSV(t *testing.T, path string) [][]string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma, r.Comment = '\t', '#'
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestReference(t *testing.T) {
	for _, row := range readTSV(t, "../testdata/numbers.tsv") {
		n, err := strconv.ParseInt(row[0], 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := Cardinal(n, Options{}); err != nil || got != row[1] {
			t.Errorf("Cardinal(%d) = %q, %v; want %q", n, got, err, row[1])
		}
		if got, err := Ordinal(n, Options{}); err != nil || got != row[2] {
			t.Errorf("Ordinal(%d) = %q, %v; want %q", n, got, err, row[2])
		}
	}
	for _, row := range readTSV(t, "../testdata/money.tsv") {
		d, err := ParseDecimal(row[0])
		if err != nil {
			t.Fatal(err)
		}
		if got, err := d.Money(Options{}); err != nil || got != row[1] {
			t.Errorf("Money(%s) = %q, %v; want %q", row[0], got, err, row[1])
		}
	}
}

func TestOmitOne(t *testing.T) {
	for n, want := range map[int64]string{
		100: "жүз", 1000: "миң", 1100: "миң жүз", 1500: "миң беш жүз",
		100_000: "жүз миң", 1_000_000: "бир миллион", 1_001_000: "бир миллион бир миң",
	} {
		if got, _ := Cardinal(n, Options{OmitOne: true}); got != want {
			t.Errorf("%d: got %q, want %q", n, got, want)
		}
	}
}

func TestDecimal(t *testing.T) {
	for in, want := range map[string]string{
		"3,5": "үч бүтүн ондон беш", "0.05": "нөл бүтүн жүздөн беш",
		"-1.2500": "минус бир бүтүн жүздөн жыйырма беш", "0.125": "нөл бүтүн миңден бир жүз жыйырма беш", "7.0": "жети",
		"1 500": "бир миң беш жүз", "-0": "нөл", "007": "жети",
	} {
		d, err := ParseDecimal(in)
		if err != nil {
			t.Errorf("%q: %v", in, err)
			continue
		}
		if got, err := d.Spell(Options{}); err != nil || got != want {
			t.Errorf("%q: got %q, %v; want %q", in, got, err, want)
		}
	}
}

func TestBadInput(t *testing.T) {
	for _, in := range []string{"", " ", "abc", "1.", ".5", "1.2.3", "1,500,000", "12 34", "1500 25", "--1", "1e5", "٣"} {
		if d, err := ParseDecimal(in); err == nil {
			t.Errorf("%q: want an error, got %+v", in, d)
		}
	}
	for _, in := range []string{"1,500", "1.500", "-12,345", "999.999"} {
		if _, err := ParseDecimal(in); !errors.Is(err, ErrAmbiguous) {
			t.Errorf("%q: got %v, want ErrAmbiguous", in, err)
		}
	}
	for _, d := range []Decimal{{Int: -5}, {Int: 1, Frac: "ab"}} {
		if s, err := d.Spell(Options{}); err == nil {
			t.Errorf("%+v: got %q, want an error", d, s)
		}
	}
	if _, err := ParseDecimal("1000000000000000"); !errors.Is(err, ErrRange) {
		t.Errorf("range: got %v", err)
	}
	if _, err := Cardinal(-1<<63, Options{}); !errors.Is(err, ErrRange) {
		t.Errorf("min int64: got %v", err)
	}
	if _, err := Ordinal(-1, Options{}); err == nil {
		t.Error("want an error for a negative ordinal")
	}
	for _, in := range []string{"1.2340", "0.001"} {
		d, _ := ParseDecimal(in)
		if _, err := d.Money(Options{}); err == nil {
			t.Errorf("Money(%s): want an error", in)
		}
	}
}
