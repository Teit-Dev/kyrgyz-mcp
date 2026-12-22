package spell

import (
	"strings"
	"testing"
)

var words = strings.Fields("чоң өнүгүү суу китеп жана бар күчтүү кучак көл кол")

func checker() Checker {
	rank := map[string]int{}
	for i, w := range words {
		rank[w] = i + 1
	}
	rank["чон"] = 5000    // a common misspelling
	rank["көйгөй"] = 6000 // correct, but outside the morphology
	return Checker{
		Known: func(w string) bool { r := rank[strings.ToLower(w)]; return r > 0 && r < 1000 },
		Rank:  func(w string) int { return rank[strings.ToLower(w)] },
	}
}

func TestCheck(t *testing.T) {
	for _, c := range []struct {
		text       string
		status     Status
		suggestion string
	}{
		{"Китеп жана суу", "", ""},
		{"онугуу", Error, "өнүгүү"},
		{"Онугуу", Error, "Өнүгүү"},
		{"чон", Error, "чоң"},
		{"су", Error, "суу"},
		{"китпе", Error, "китеп"},
		{"cуу", Error, "суу"}, // Latin c
		{"көйгөй", Unsure, ""},
		{"Суу Асанбеков", Unsure, ""},
		{"ъъъъ", Unsure, ""}, // nothing to suggest
		{"ките\u0301п", "", ""},
		{"ол", Unsure, ""},
		{"АКШ iPhone 2027-жыл БШКнын", "", ""},
	} {
		issues, _ := checker().Check(c.text, 5)
		if c.status == "" {
			if len(issues) != 0 {
				t.Errorf("%q: unexpected %+v", c.text, issues)
			}
			continue
		}
		if len(issues) != 1 || issues[0].Status != c.status {
			t.Errorf("%q: got %+v, want %s", c.text, issues, c.status)
			continue
		}
		if c.suggestion != "" && (len(issues[0].Suggestions) == 0 || issues[0].Suggestions[0].Word != c.suggestion) {
			t.Errorf("%q: got %+v, want %q", c.text, issues[0].Suggestions, c.suggestion)
		}
	}
}

func TestOffsetsAndLimit(t *testing.T) {
	issues, n := checker().Check("суу, онугуу чон", 0)
	if n != 3 || len(issues) != 2 || issues[0].Offsets[0] != 5 || issues[1].Offsets[0] != 12 || issues[0].Suggestions != nil {
		t.Errorf("%d %+v", n, issues)
	}
}

func TestRestore(t *testing.T) {
	for in, want := range map[string]string{
		"онугуу": "өнүгүү", "Кучтуу": "Күчтүү", "чон": "чоң",
		"кол": "кол", // a real word stays, even if көл was meant
		"zzz": "zzz", "АКШ": "АКШ",
	} {
		if got := checker().Restore(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestContext(t *testing.T) {
	c := checker()
	rank, known := c.Rank, c.Known
	more := map[string]int{"үчүн": 6, "учун": 1601, "кол": 111, "көл": 12}
	c.Rank = func(w string) int {
		if r := more[w]; r > 0 {
			return r
		}
		return rank(w)
	}
	c.Known = func(w string) bool { return more[strings.ToLower(w)] > 0 || known(w) }
	issues, _ := c.Check("Китеп учун, учун кол", 3) // кол is frequent itself
	if len(issues) != 1 || issues[0].Status != Context || issues[0].Suggestions[0].Word != "үчүн" || len(issues[0].Offsets) != 2 {
		t.Errorf("got %+v", issues)
	}
}

func TestManyUnknownWords(t *testing.T) {
	searches := 0
	c := checker()
	known := c.Known
	c.Known = func(w string) bool { searches++; return known(w) }
	var b strings.Builder
	for i := range 2000 {
		b.WriteString(strings.Repeat("ъ", 8+i%10) + string([]rune(alphabet)[i%36]) + string([]rune(alphabet)[i/36%36]) + " ")
	}
	if issues, n := c.Check(b.String(), 3); n != 2000 || len(issues) == 0 {
		t.Errorf("%d words, %d issues", n, len(issues))
	}
	if searches > 1_000_000 {
		t.Errorf("%d lookups: the work must be limited", searches)
	}
}
