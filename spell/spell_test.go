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
	if n != 3 || len(issues) != 2 || issues[0].Offset != 5 || issues[1].Offset != 12 || issues[0].Suggestions != nil {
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
