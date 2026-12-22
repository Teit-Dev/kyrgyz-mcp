package dict

import (
	"strings"
	"testing"
)

const testEntries = `{"word":"боштондук","pos":"noun","lang":"en","glosses":["freedom, liberty"]}
{"word":"баруу","pos":"verb","lang":"en","glosses":["to go (to a place)"]}
{"word":"экзогамия","pos":"noun","lang":"ru","glosses":["спец. экзогамия"]}
`

const testTranslations = `{"ru":"рука","pos":"noun","sense":"кисть","ky":["кол"]}
{"ru":"ёж","pos":"noun","ky":["кирпи"]}
{"en":"hedgehog","pos":"noun","ky":["кирпи"]}
{"en":"Geology","source":"wikipedia","ky":["геология"]}
`

func TestLookup(t *testing.T) {
	d, err := Read(strings.NewReader(testEntries), strings.NewReader(testTranslations))
	if err != nil {
		t.Fatal(err)
	}
	if e, _ := d.Kyrgyz("Боштондук"); len(e) != 1 || e[0].Glosses[0] != "freedom, liberty" {
		t.Errorf("ky: %+v", e)
	}
	if _, tr := d.Kyrgyz("кол"); len(tr) != 1 || tr[0].Russian != "рука" {
		t.Errorf("ky to ru: %+v", tr)
	}
	if e, _ := d.English("liberty"); len(e) != 1 || e[0].Word != "боштондук" {
		t.Errorf("en: %+v", e)
	}
	if e, _ := d.English("to go"); len(e) != 1 || e[0].Word != "баруу" {
		t.Errorf("en verb: %+v", e)
	}
	if e, _ := d.Russian("экзогамия"); len(e) != 1 {
		t.Errorf("ru gloss: %+v", e)
	}
	if _, tr := d.Russian("еж"); len(tr) != 1 || tr[0].Kyrgyz[0] != "кирпи" {
		t.Errorf("ru: %+v", tr)
	}
	if _, tr := d.English("hedgehog"); len(tr) != 1 || tr[0].Kyrgyz[0] != "кирпи" {
		t.Errorf("en translation: %+v", tr)
	}
	if _, tr := d.English("geology"); len(tr) != 1 || tr[0].Source != "wikipedia" {
		t.Errorf("wikipedia: %+v", tr)
	}
	if _, tr := d.Kyrgyz("кирпи"); len(tr) != 2 || tr[1].English != "hedgehog" {
		t.Errorf("ky to ru and en: %+v", tr)
	}
	if e, tr := d.Russian("нет такого"); e != nil || tr != nil {
		t.Errorf("unknown: %+v %+v", e, tr)
	}
	if _, err := Read(strings.NewReader("{"), strings.NewReader("")); err == nil {
		t.Error("want an error for broken data")
	}
	if _, err := Read(strings.NewReader(""), strings.NewReader(`{"ky":["кирпи"]}`)); err == nil {
		t.Error("want an error for a translation without a source word")
	}
}
