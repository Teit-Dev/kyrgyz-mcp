package server

import (
	"encoding/csv"
	"os"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Teit-Dev/kyrgyz-mcp/internal/data"
)

// withData skips the test when the data packages are not installed. CI installs
// them.
func withData(t *testing.T) *data.Store {
	t.Helper()
	dir, err := data.DefaultDir()
	if err != nil {
		t.Skip(err)
	}
	s := &data.Store{Dir: dir}
	for _, p := range data.Packages {
		if !s.Installed(p) {
			t.Skipf("%s is not installed: run kyrgyz-mcp data install", p.Name)
		}
	}
	return s
}

func first(v any) map[string]any {
	list, _ := v.([]any)
	if len(list) == 0 {
		return nil
	}
	m, _ := list[0].(map[string]any)
	return m
}

func TestMissingDataIsExplained(t *testing.T) {
	cs := inMemory(t, Config{Data: &data.Store{Dir: t.TempDir()}})
	for tool, in := range map[string]args{
		"ky_analyze": {"text": "китеп"}, "ky_inflect": {"lemma": "китеп"},
		"ky_spellcheck": {"text": "китеп"}, "ky_dictionary": {"word": "китеп"},
	} {
		_, r := call(t, cs, tool, in)
		if text := r.Content[0].(*mcp.TextContent).Text; !r.IsError || !strings.Contains(text, "kyrgyz-mcp data install") {
			t.Errorf("%s: got %q", tool, text)
		}
	}
}

func TestNormalizeWithoutData(t *testing.T) {
	cs := inMemory(t, Config{})
	out, _ := call(t, cs, "ky_normalize", args{"text": "Taлаc", "restore_letters": true})
	if note, _ := out["note"].(string); out["text"] != "Талас" || !strings.Contains(note, "not restored") {
		t.Errorf("got %v", out)
	}
}

func TestLanguageTools(t *testing.T) {
	cs := inMemory(t, Config{Data: withData(t)})

	out, _ := call(t, cs, "ky_analyze", args{"text": "китептерге"})
	r := first(first(out["words"])["readings"])
	if r["lemma"] != "китеп" || r["case"] != "dative" || r["number"] != "plural" {
		t.Errorf("analyze: %v", out)
	}
	out, _ = call(t, cs, "ky_analyze", args{"text": "шкщдук"})
	if first(out["words"])["found"] != false {
		t.Errorf("unknown word: %v", out)
	}

	out, _ = call(t, cs, "ky_spellcheck", args{"text": "Чон өнугүү"})
	if len(out["issues"].([]any)) != 2 || first(first(out["issues"])["suggestions"])["word"] != "Чоң" {
		t.Errorf("spellcheck: %v", out)
	}
	out, _ = call(t, cs, "ky_normalize", args{"text": "онугуу", "restore_letters": true})
	if out["text"] != "өнүгүү" {
		t.Errorf("restore: %v", out)
	}

	for _, in := range []args{{"word": "китептерге"}, {"word": "книга", "from": "ru"}, {"word": "book", "from": "en"}} {
		if out, _ := call(t, cs, "ky_dictionary", in); out["found"] != true {
			t.Errorf("dictionary %v: %v", in, out)
		}
	}

	for _, in := range []args{
		{"lemma": "шкщдук"}, {"lemma": ""}, {"lemma": "китеп", "tense": "past"},
		{"lemma": "бар", "case": "dative", "person": "1sg"}, {"lemma": "бар"},
	} {
		if out, r := call(t, cs, "ky_inflect", in); !r.IsError {
			t.Errorf("inflect %v: want an error, got %v", in, out)
		}
	}
}

func TestNegativePast(t *testing.T) {
	cs := inMemory(t, Config{Data: withData(t)})
	for _, c := range []struct{ lemma, person, form, variant string }{
		{"баруу", "1sg", "барган жокмун", "барбадым"},
		{"баруу", "2plp", "барган жоксуздар", "барбадыңыздар"},
		{"баруу", "3pl", "барышкан жок", "барышпады"},
		{"келүү", "2pl", "келген жоксуңар", "келбедиңер"},
		{"болуу", "1pl", "болгон жокпуз", "болбодук"},
		{"көрүү", "2pl", "көргөн жоксуңар", "көрбөдүңөр"},
	} {
		out, _ := call(t, cs, "ky_inflect", args{"lemma": c.lemma, "kind": "verb", "tense": "past_definite", "person": c.person, "negative": true})
		f := first(out["forms"])
		found := false
		for _, v := range f["variants"].([]any) {
			found = found || v == c.variant
		}
		if f["form"] != c.form || !found {
			t.Errorf("%v: %v", c, f)
		}
	}
}

// TestInflection compares the forms with testdata/inflection.tsv.
func TestInflection(t *testing.T) {
	cs := inMemory(t, Config{Data: withData(t)})
	f, err := os.Open("../../testdata/inflection.tsv")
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
		in := args{"lemma": row[0], "kind": row[1]}
		a, b, c := row[2], row[3], row[4]
		if row[1] == "noun" {
			in["number"], in["case"] = a, b
			if c != "" {
				in["possessor"] = c
			}
		} else {
			in["tense"], in["person"], in["negative"] = a, b, c == "negative"
		}
		out, _ := call(t, cs, "ky_inflect", in)
		if got := first(out["forms"])["form"]; got != row[5] {
			t.Errorf("%v: got %v, want %s", row[:5], got, row[5])
		}
	}
}

func TestPrompts(t *testing.T) {
	cs := inMemory(t, Config{})
	r, err := cs.GetPrompt(t.Context(), &mcp.GetPromptParams{Name: "proofread_kyrgyz", Arguments: map[string]string{"text": "онугуу"}})
	if err != nil || !strings.Contains(r.Messages[0].Content.(*mcp.TextContent).Text, "онугуу") {
		t.Errorf("got %+v, %v", r, err)
	}
	if _, err := cs.GetPrompt(t.Context(), &mcp.GetPromptParams{Name: "check_kyrgyz_translation"}); err == nil {
		t.Error("want an error for missing arguments")
	}
}

func TestInflectNamesAndPhrases(t *testing.T) {
	cs := inMemory(t, Config{Data: withData(t)})
	for lemma, want := range map[string]string{
		"Садыр Жапаров": "Садыр Жапаровго", "Бишкек шаары": "Бишкек шаарына", "Кыргыз тили": "Кыргыз тилине",
		"шаары": "шаарына", "Асель": "Аселге", "Турсун": "Турсунга", "Жылдыз": "Жылдызга", "Улан": "Уланга",
		"ал": "ага", "баары": "баарына", "КР": "КРга", "договор": "договорго", "спектакль": "спектаклге",
	} {
		out, r := call(t, cs, "ky_inflect", args{"lemma": lemma, "case": "dative"})
		if got := first(out["forms"])["form"]; got != want {
			t.Errorf("%s: got %v, want %s (%v)", lemma, got, want, r.Content[0].(*mcp.TextContent).Text)
		}
	}
	for _, lemma := range []string{"ЖЧК", "БУУ", "шкщдук", "сүрөсү", "китептер"} {
		if out, r := call(t, cs, "ky_inflect", args{"lemma": lemma, "case": "dative"}); !r.IsError {
			t.Errorf("%s: want an error, got %v", lemma, out)
		}
	}
	out, _ := call(t, cs, "ky_inflect", args{"lemma": "Бишкек шаары"})
	if forms, _ := out["forms"].([]any); len(forms) != 6 || out["lemma"] != "Бишкек шаары" {
		t.Errorf("table: %v", out)
	}
}
