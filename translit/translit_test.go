package translit

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestEveryLetter(t *testing.T) {
	want := map[Scheme]string{
		BGN:      "a b v g d e yo j z i y k l m n ng o ö p r s t u ü f kh ts ch sh shch ˮ y ʼ e yu ya",
		Turkic:   "a b v g d e yo c z i y k l m n ñ o ö p r s t u ü f h ts ç ş şç ʺ ı ʹ e yu ya",
		Passport: "a b v g d e e zh z i i k l m n n o o p r s t u u f kh ts ch sh shch ie y - e iu ia",
	}
	letters := []rune(Alphabet)
	if len(letters) != 36 {
		t.Fatalf("alphabet has %d letters", len(letters))
	}
	for s, row := range want {
		for i, w := range strings.Fields(row) {
			if w == "-" {
				w = ""
			}
			// A consonant in front keeps е in its plain form.
			if got := ToLatin("б"+string(letters[i]), s); got != "b"+w {
				t.Errorf("%s %c: got %q, want %q", s, letters[i], got, "b"+w)
			}
		}
	}
}

func TestToLatin(t *testing.T) {
	for _, c := range []struct {
		s        Scheme
		in, want string
	}{
		{BGN, "Кыргызстан", "Kyrgyzstan"},
		{BGN, "Ысык-Көл", "Ysyk-Köl"},
		{BGN, "Жеңиш Чокусу", "Jengish Chokusu"},
		{BGN, "Шаар ШААР Ш", "Shaar SHAAR Sh"},
		{BGN, "ЖЧ", "JCH"},
		{BGN, "и\u0306", "y"}, // decomposed й
		{BGN, "2026-жыл, Teit dev!", "2026-jyl, Teit dev!"},
		{Turkic, "Ысык-Көл", "Isık-Köl"},
		{Turkic, "Жаңы үй", "Cañı üy"},
		{Turkic, "Иш, эл, Европа, поезд, кеме", "İş, el, Yevropa, poyezd, keme"},
		{Turkic, "ИШ", "İŞ"},
		{Passport, "Айгүл Жумагулова", "Aigul Zhumagulova"},
		{Passport, "Чүй Айтматов", "Chui Aitmatov"},
		{Passport, "Юлия", "Iuliia"},
	} {
		if got := ToLatin(c.in, c.s); got != c.want {
			t.Errorf("%s %q: got %q, want %q", c.s, c.in, got, c.want)
		}
	}
}

func TestRoundTripWords(t *testing.T) {
	words := strings.Fields(`Кыргызстан Бишкек Ысык-Көл Жалал-Абад айыл кыял жыйырма
		кыйын быйыл аял коён үй уй ыйык суу тоо чөйчөк жаңы шаар эл эне мектеп китептерге
		алынган белгиленген айтса кетсең жатсаңыз башчы жумушчу кечээ дээрлик кээ таблица алганга Кыргызстанга жеңе уятсыз касиет щётка Щербаков башчы
		өлкө түндүк чач башкы аюу бою байыркы ШААР`)
	for _, s := range []Scheme{BGN, Turkic} {
		for _, w := range words {
			r, err := ToCyrillic(ToLatin(w, s), s)
			if err != nil || r.Text != w {
				t.Errorf("%s %q -> %q -> %q (%v)", s, w, ToLatin(w, s), r.Text, err)
			}
		}
	}
}

func TestAmbiguitiesAreReported(t *testing.T) {
	r, _ := ToCyrillic("jangy", BGN)
	if r.Text != "жаңы" || len(r.Ambiguities) != 2 {
		t.Errorf("got %+v", r)
	}
	if r, _ := ToCyrillic("cañı", Turkic); r.Text != "жаңы" || len(r.Ambiguities) != 0 {
		t.Errorf("got %+v", r)
	}
	if _, err := ToCyrillic("Aigul", Passport); !errors.Is(err, ErrNotReversible) {
		t.Errorf("passport: got %v", err)
	}
}

func TestParse(t *testing.T) {
	if s, err := Parse(""); err != nil || s != BGN {
		t.Errorf("default: %v %v", s, err)
	}
	if _, err := Parse("nope"); err == nil {
		t.Error("want an error for an unknown scheme")
	}
}

func FuzzTranslit(f *testing.F) {
	f.Add("Жаңы үй, ШААР 2026")
	f.Add("shchyyng ʼ I İ")
	f.Fuzz(func(t *testing.T, in string) {
		if !utf8.ValidString(in) {
			t.Skip()
		}
		for _, s := range []Scheme{BGN, Turkic, Passport} {
			lat := ToLatin(in, s)
			if strings.ContainsAny(lat, Alphabet+strings.ToUpper(Alphabet)) {
				t.Errorf("%s left Cyrillic letters in %q", s, lat)
			}
			if s == Passport {
				continue
			}
			if r, err := ToCyrillic(lat, s); err != nil || !utf8.ValidString(r.Text) {
				t.Errorf("%s reverse of %q failed: %v", s, lat, err)
			}
		}
	})
}

// A text in another scheme must not turn into nonsense, or worse.
func TestOtherScheme(t *testing.T) {
	for in, want := range map[string]string{
		"Chuy": "Чуй", "Kyrgyzstan": "Кыргызстан", "Bishkek": "Бишкек", "jakshy": "жакшы", "Zhumush": "Жумуш",
	} {
		if r, _ := ToCyrillic(in, Turkic); r.Text != want || r.Foreign == 0 {
			t.Errorf("%s: got %+v, want %s", in, r, want)
		}
	}
	for in, want := range map[string]string{"Rahmat": "Рахмат", "zhakshy": "жакшы", "Çüy": "Чүй"} {
		if r, _ := ToCyrillic(in, BGN); r.Text != want || r.Foreign == 0 {
			t.Errorf("%s: got %+v, want %s", in, r, want)
		}
	}
	for _, s := range []Scheme{BGN, Turkic} {
		if r, _ := ToCyrillic(ToLatin("Жаңы үй, чоң шаар, хор, цирк, щётка, объект", s), s); r.Foreign != 0 {
			t.Errorf("%s: %d foreign letters in its own text", s, r.Foreign)
		}
	}
}

func TestUnknownScheme(t *testing.T) {
	if _, err := ToCyrillic("salam", "nope"); !errors.Is(err, ErrUnknownScheme) {
		t.Errorf("got %v", err)
	}
	if r, err := ToCyrillic("salam", ""); err != nil || r.Text != "салам" {
		t.Errorf("empty scheme: %+v, %v", r, err)
	}
	if Table("nope") != nil {
		t.Error("want no table for an unknown scheme")
	}
}
