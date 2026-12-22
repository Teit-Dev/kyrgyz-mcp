package datewords

import (
	"encoding/csv"
	"os"
	"testing"
)

func TestReference(t *testing.T) {
	f, err := os.Open("../testdata/dates.tsv")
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
	for _, row := range rows {
		o := Options{Style: Style(row[1]), Case: Case(row[2])}
		if row[1] == "spoken" {
			o = Options{Style: Words, Spoken: true}
		}
		write := Date
		if len(row[0]) == 5 {
			write = Time
		}
		if got, err := write(row[0], o); err != nil || got != row[3] {
			t.Errorf("%v = %q, %v; want %q", row[:3], got, err, row[3])
		}
	}
}

func TestBadInput(t *testing.T) {
	for _, in := range []string{"", "2027-02-29", "2027-13-01", "31.02.2027", "03/21/2027", "0000-01-01", "2027-3-1"} {
		if got, err := Date(in, Options{}); err == nil {
			t.Errorf("Date(%q) = %q, want an error", in, got)
		}
	}
	for _, in := range []string{"", "24:00", "9:5", "905", "12:60"} {
		if got, err := Time(in, Options{}); err == nil {
			t.Errorf("Time(%q) = %q, want an error", in, got)
		}
	}
	for in, want := range map[string]string{"21.03.2027": "2027-жылдын 21-марты", "1.2.2027": "2027-жылдын 1-февралы"} {
		if got, err := Date(in, Options{}); err != nil || got != want {
			t.Errorf("Date(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if got, _ := Time("9:05", Options{}); got != "саат 09:05" {
		t.Errorf("9:05: got %q", got)
	}
	if _, err := Date("2027-03-21", Options{Case: "bogus"}); err == nil {
		t.Error("want an error for a bad option")
	}
	if _, err := ParseCase("vocative"); err == nil {
		t.Error("want an error for an unknown case")
	}
	if _, err := ParseStyle("roman"); err == nil {
		t.Error("want an error for an unknown style")
	}
}
