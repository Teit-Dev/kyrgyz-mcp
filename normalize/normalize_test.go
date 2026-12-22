package normalize

import (
	"testing"
	"unicode/utf8"
)

func TestText(t *testing.T) {
	for _, c := range []struct {
		in, want string
		rule     Rule // empty: nothing must change
	}{
		{"Кыргызстан, өлкө. 2027-жыл", "Кыргызстан, өлкө. 2027-жыл", ""},
		{"аи\u0306ыл", "айыл", Unicode},
		{"рес\u00adпуб\u200bлика", "республика", Invisible},
		{"дѳңгѳлѳк", "дөңгөлөк", Variant},
		{"таҥ", "таң", Variant},
		{"Taлаc", "Талас", Homoglyph},
		{"HАРЫН", "НАРЫН", Homoglyph},
		{"Кaрa-Көл", "Кара-Көл", Homoglyph},
		{"дöңгöлöк", "дөңгөлөк", Homoglyph},
		{"об’ект", "об'ект", Apostrophe},
		{"  бир\u00a0 эки , үч !\t\r\nтөрт ", "бир эки, үч!\nтөрт", Space},
		{"кита́п кыргы́змын", "китап кыргызмын", Stress},
		{"боштук ,үтүр", "боштук, үтүр", Space},
		{"- бир\n  - эки\n    - үч", "- бир\n  - эки\n    - үч", ""},
		{"  - бир\n  - эки", "  - бир\n  - эки", ""},
		{"iPhoneго HPге CEOго Facebook Türkiye cop", "iPhoneго HPге CEOго Facebook Türkiye cop", ""},
		{".gitignore жана .env", ".gitignore жана .env", ""},
	} {
		r := Text(c.in)
		if r.Text != c.want {
			t.Errorf("%q: got %q, want %q", c.in, r.Text, c.want)
		}
		if c.rule == "" {
			if len(r.Changes) != 0 {
				t.Errorf("%q: unexpected changes %+v", c.in, r.Changes)
			}
		} else if len(r.Changes) != 1 || r.Changes[0].Rule != c.rule {
			t.Errorf("%q: changes %+v, want only %s", c.in, r.Changes, c.rule)
		}
	}
}

func FuzzIdempotent(f *testing.F) {
	f.Add("и\u200b\u0306")
	f.Add("  а ,б \n \n  в")
	f.Add("Taлаc , ѳ ’ \u200b\r\n")
	f.Fuzz(func(t *testing.T, in string) {
		if !utf8.ValidString(in) {
			t.Skip()
		}
		once := Text(in).Text
		if twice := Text(once); twice.Text != once {
			t.Errorf("%q -> %q -> %q", in, once, twice.Text)
		}
	})
}
