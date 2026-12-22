// Package datewords writes dates and times in Kyrgyz.
package datewords

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Teit-Dev/kyrgyz-mcp/numwords"
)

// Errors returned for unusable input.
var (
	ErrDate = errors.New("the date must be a real calendar date in the form YYYY-MM-DD or DD.MM.YYYY")
	ErrTime = errors.New("the time must be in the form HH:MM, from 00:00 to 23:59")
)

// Style selects digits or words.
type Style string

const (
	// Numeric keeps digits: "2027-жылдын 21-марты".
	Numeric Style = "numeric"
	// Words spells everything: "эки миң жыйырма жетинчи жылдын жыйырма биринчи марты".
	Words Style = "words"
)

// Case is a Kyrgyz grammatical case.
type Case string

// The six cases.
const (
	Nominative Case = "nominative" // атооч
	Genitive   Case = "genitive"   // илик
	Dative     Case = "dative"     // барыш
	Accusative Case = "accusative" // табыш
	Locative   Case = "locative"   // жатыш
	Ablative   Case = "ablative"   // чыгыш
)

// Months in the possessive form that follows a day number.
var months = [...]string{
	"январы", "февралы", "марты", "апрели", "майы", "июну",
	"июлу", "августу", "сентябры", "октябры", "ноябры", "декабры",
}

// Options changes the output. The zero value means Numeric and Nominative.
type Options struct {
	Style   Style
	Case    Case
	OmitOne bool // see numwords.Options
	// Spoken gives times in Words the everyday form: "саат тогуздан беш мүнөт
	// өттү" instead of "саат тогуз беш мүнөт", "саат он төрт жарым" for 14:30,
	// "түн ортосу" for midnight.
	Spoken bool
}

// ParseStyle validates a style name; empty means Numeric.
func ParseStyle(s string) (Style, error) {
	switch v := Style(s); v {
	case "":
		return Numeric, nil
	case Numeric, Words:
		return v, nil
	}
	return "", fmt.Errorf("unknown style %q: use numeric or words", s)
}

// ParseCase validates a case name; empty means Nominative.
func ParseCase(s string) (Case, error) {
	switch v := Case(s); v {
	case "":
		return Nominative, nil
	case Nominative, Genitive, Dative, Accusative, Locative, Ablative:
		return v, nil
	}
	return "", fmt.Errorf("unknown case %q: use nominative, genitive, dative, accusative, locative or ablative", s)
}

func (o Options) check() error {
	if _, err := ParseStyle(string(o.Style)); err != nil {
		return err
	}
	_, err := ParseCase(string(o.Case))
	return err
}

// Date writes a date given as YYYY-MM-DD or DD.MM.YYYY.
func Date(date string, o Options) (string, error) {
	if err := o.check(); err != nil {
		return "", err
	}
	d, err := time.Parse("2006-01-02", date)
	if err != nil {
		d, err = time.Parse("2.1.2006", date)
	}
	if err != nil {
		return "", ErrDate
	}
	if d.Year() == 0 {
		return "", fmt.Errorf("year 0 does not exist: %w", ErrDate)
	}
	month := decline(months[d.Month()-1], o.Case)
	if o.Style != Words {
		return fmt.Sprintf("%d-жылдын %d-%s", d.Year(), d.Day(), month), nil
	}
	n := numwords.Options{OmitOne: o.OmitOne}
	year, err := numwords.Ordinal(int64(d.Year()), n)
	if err != nil {
		return "", err
	}
	day, err := numwords.Ordinal(int64(d.Day()), n)
	if err != nil {
		return "", err
	}
	return year + " жылдын " + day + " " + month, nil
}

// Time writes a time given as HH:MM on the 24-hour clock.
func Time(hhmm string, o Options) (string, error) {
	if err := o.check(); err != nil {
		return "", err
	}
	if len(hhmm) == 4 && hhmm[1] == ':' {
		hhmm = "0" + hhmm // 9:05
	}
	t, err := time.Parse("15:04", hhmm)
	if err != nil || len(hhmm) != 5 {
		return "", ErrTime
	}
	if o.Style != Words {
		return "саат " + hhmm, nil
	}
	if o.Spoken {
		return spokenTime(t.Hour(), t.Minute()), nil
	}
	h, _ := numwords.Cardinal(int64(t.Hour()), numwords.Options{})
	if t.Minute() == 0 {
		return "саат " + h, nil
	}
	m, _ := numwords.Cardinal(int64(t.Minute()), numwords.Options{})
	return "саат " + h + " " + m + " мүнөт", nil
}

var ablative = map[string]string{
	"бир": "бирден", "эки": "экиден", "үч": "үчтөн", "төрт": "төрттөн", "беш": "бештен",
	"алты": "алтыдан", "жети": "жетиден", "сегиз": "сегизден", "тогуз": "тогуздан",
	"он": "ондон", "жыйырма": "жыйырмадан",
}

func spokenTime(hour, minute int) string {
	h, _ := numwords.Cardinal(int64(hour), numwords.Options{})
	if minute == 0 {
		if hour == 0 {
			return "түн ортосу"
		}
		return "саат " + h
	}
	if minute == 30 && hour > 0 {
		return "саат " + h + " жарым"
	}
	m, _ := numwords.Cardinal(int64(minute), numwords.Options{})
	from := "түн ортосунан"
	if hour > 0 {
		w := strings.Fields(h)
		w[len(w)-1] = ablative[w[len(w)-1]]
		from = "саат " + strings.Join(w, " ")
	}
	return from + " " + m + " мүнөт өттү"
}

var dative = map[string]string{
	"бир": "бирге", "эки": "экиге", "үч": "үчкө", "төрт": "төрткө", "беш": "бешке",
	"алты": "алтыга", "жети": "жетиге", "сегиз": "сегизге", "тогуз": "тогузга",
	"он": "онго", "жыйырма": "жыйырмага",
}

// TimeLeft is the other everyday form for the second half of an hour, counted
// to the next one: 08:55 is "саат тогузга беш мүнөт калды". It is as correct as
// the form that Time gives with Spoken. For minutes up to 30 it returns "".
func TimeLeft(hhmm string) (string, error) {
	if _, err := Time(hhmm, Options{}); err != nil {
		return "", err
	}
	t, _ := time.Parse("15:04", hhmm)
	if t.Minute() <= 30 {
		return "", nil
	}
	m, _ := numwords.Cardinal(int64(60-t.Minute()), numwords.Options{})
	to := "түн ортосуна"
	if next := t.Hour() + 1; next < 24 {
		h, _ := numwords.Cardinal(int64(next), numwords.Options{})
		w := strings.Fields(h)
		w[len(w)-1] = dative[w[len(w)-1]]
		to = "саат " + strings.Join(w, " ")
	}
	return to + " " + m + " мүнөт калды", nil
}

// decline adds case endings to a month that already has the third-person
// possessive ending. After it the endings are -нын, -на, -н, -нда, -нан, with
// vowels in harmony with the last one: ы, у take а; и takes е.
func decline(m string, c Case) string {
	narrow, wide := "ы", "а"
	switch {
	case strings.HasSuffix(m, "и"):
		narrow, wide = "и", "е"
	case strings.HasSuffix(m, "у"):
		narrow = "у"
	}
	switch c {
	case Genitive:
		return m + "н" + narrow + "н"
	case Dative:
		return m + "н" + wide
	case Accusative:
		return m + "н"
	case Locative:
		return m + "нд" + wide
	case Ablative:
		return m + "н" + wide + "н"
	}
	return m
}
