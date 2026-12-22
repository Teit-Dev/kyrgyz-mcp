package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Teit-Dev/kyrgyz-mcp/datewords"
	"github.com/Teit-Dev/kyrgyz-mcp/internal/data"
	"github.com/Teit-Dev/kyrgyz-mcp/langid"
	"github.com/Teit-Dev/kyrgyz-mcp/normalize"
	"github.com/Teit-Dev/kyrgyz-mcp/numwords"
	"github.com/Teit-Dev/kyrgyz-mcp/translit"
)

// Confidence values: exact results follow fixed rules, the others are guesses.
const (
	exact  = "exact"
	high   = "high"
	medium = "medium"
	low    = "low"
)

type translitIn struct {
	Text      string `json:"text" jsonschema:"text to convert"`
	Direction string `json:"direction,omitempty" jsonschema:"to_latin (default) or to_cyrillic"`
	Scheme    string `json:"scheme,omitempty" jsonschema:"bgn_pcgn (default), common_turkic, or passport for names in travel documents (to_latin only)"`
}

type translitOut struct {
	Text        string               `json:"text"`
	Scheme      string               `json:"scheme"`
	Official    bool                 `json:"official" jsonschema:"always false: Kyrgyz has no official Latin alphabet"`
	Confidence  string               `json:"confidence" jsonschema:"exact, high, medium, or low when the text does not follow the scheme"`
	Note        string               `json:"note,omitempty"`
	Ambiguities []translit.Ambiguity `json:"ambiguities,omitempty" jsonschema:"places with more than one reading, to_cyrillic only"`
	More        int                  `json:"more_ambiguities,omitempty" jsonschema:"number of such places left out"`
	Source      Source               `json:"source"`
}

type normalizeIn struct {
	Text           string `json:"text" jsonschema:"text to clean"`
	RestoreLetters bool   `json:"restore_letters,omitempty" jsonschema:"also put ө, ү, ң back where о, у, н were typed, only when one spelling is clearly right: онугуу becomes өнүгүү"`
}

type normalizeOut struct {
	Text    string             `json:"text"`
	Changed bool               `json:"changed"`
	Changes []normalize.Change `json:"changes,omitempty"`
	Note    string             `json:"note,omitempty"`
	Source  Source             `json:"source"`
}

// numberText accepts "1500" and 1500: models send both.
type numberText string

func (n *numberText) UnmarshalJSON(b []byte) error {
	var v any
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	if err := d.Decode(&v); err != nil {
		return err
	}
	switch v := v.(type) {
	case string:
		*n = numberText(v)
	case json.Number:
		// In a JSON number the dot always separates decimals.
		s := v.String()
		if i := strings.IndexByte(s, '.'); i >= 0 && len(s)-i == 4 {
			s += "0"
		}
		*n = numberText(s)
	default:
		return errors.New("number must be a string or a number")
	}
	return nil
}

type numberIn struct {
	Number  numberText `json:"number" jsonschema:"digits, for example 1500, -7, 3.5 or 1 500,25; a comma or a dot separates decimals, never thousands"`
	Kind    string     `json:"kind,omitempty" jsonschema:"cardinal (default), ordinal, or money for som and tyiyn"`
	OmitOne bool       `json:"omit_one,omitempty" jsonschema:"everyday form without бир: миң беш жүз instead of бир миң беш жүз"`
}

type wordsOut struct {
	Text     string   `json:"text"`
	Variants []string `json:"variants,omitempty" jsonschema:"other correct forms with the same meaning"`
	Source   Source   `json:"source"`
}

type dateIn struct {
	Date    string `json:"date,omitempty" jsonschema:"YYYY-MM-DD or DD.MM.YYYY"`
	Time    string `json:"time,omitempty" jsonschema:"HH:MM, 24-hour clock"`
	Style   string `json:"style,omitempty" jsonschema:"numeric (default): 2027-жылдын 21-марты; words: everything spelled out"`
	Case    string `json:"case,omitempty" jsonschema:"grammatical case of the date, nominative by default"`
	Spoken  bool   `json:"spoken,omitempty" jsonschema:"with style words, everyday time: саат тогуздан беш мүнөт өттү instead of саат тогуз беш мүнөт; after half past the form with калды is in variants"`
	OmitOne bool   `json:"omit_one,omitempty" jsonschema:"in words: миң тогуз жүз instead of бир миң тогуз жүз"`
}

type detectIn struct {
	Text string `json:"text" jsonschema:"text in one or several languages"`
}

type detectOut struct {
	Language   string         `json:"language" jsonschema:"main language: ky, ru, kk, uz, en, or und when unknown"`
	Shares     []langid.Share `json:"shares"`
	Words      int            `json:"words"`
	Confidence string         `json:"confidence" jsonschema:"high, medium or low"`
	Source     Source         `json:"source"`
}

func addTools(s *mcp.Server, c Config) {
	add(s, c, "ky_transliterate", "Transliterate Kyrgyz",
		"Convert Kyrgyz between Cyrillic and Latin. The Latin schemes are unofficial. Conversion to Cyrillic is approximate and lists its ambiguities.",
		enums{
			"direction": {"to_latin", "to_cyrillic"},
			"scheme":    {string(translit.BGN), string(translit.Turkic), string(translit.Passport)},
		},
		func(in translitIn) string { return in.Text }, transliterate)

	add(s, c, "ky_normalize", "Clean Kyrgyz text",
		"Fix Unicode form, Latin letters inside Cyrillic words, wrong variants of ө, ү, ң, stress marks, invisible characters, apostrophes and spaces. For other mistakes use ky_spellcheck.",
		nil, func(in normalizeIn) string { return in.Text },
		func(in normalizeIn) (normalizeOut, error) {
			r := normalize.Text(in.Text)
			out := normalizeOut{Text: r.Text, Changes: r.Changes, Source: own("normalization rules")}
			if in.RestoreLetters {
				text, changed, err := language{c.Data}.restore(r.Text)
				var missing data.NotInstalledError
				if errors.As(err, &missing) {
					out.Changed = out.Text != in.Text
					out.Note = "the text was cleaned, but the letters ө, ү, ң were not restored: " + missing.Error()
					return out, nil
				} else if err != nil {
					return normalizeOut{}, err
				}
				out.Text = text
				out.Changes = append(out.Changes, changed...)
				if len(changed) > 0 {
					out.Source.Name += " and " + packageSource("morphology").Name
					out.Source.License += " and " + packageSource("morphology").License
				}
			}
			out.Changed = out.Text != in.Text
			return out, nil
		})

	add(s, c, "ky_number_to_words", "Number to Kyrgyz words",
		"Spell a number in Kyrgyz: cardinal, ordinal, or an amount in som and tyiyn.",
		enums{"kind": {"cardinal", "ordinal", "money"}},
		func(in numberIn) string { return string(in.Number) }, number)

	add(s, c, "ky_date_to_words", "Date to Kyrgyz words",
		"Write a date, a time or both in Kyrgyz, with the date in the requested grammatical case.",
		enums{
			"style": {string(datewords.Numeric), string(datewords.Words)},
			"case": {string(datewords.Nominative), string(datewords.Genitive), string(datewords.Dative),
				string(datewords.Accusative), string(datewords.Locative), string(datewords.Ablative)},
		},
		func(in dateIn) string { return in.Date + in.Time }, date)

	add(s, c, "ky_detect_language", "Detect Kyrgyz",
		"Tell Kyrgyz from Russian, Kazakh, Uzbek and English and give the share of each in mixed text. Rule-based: short neutral phrases may come back as und.",
		nil, func(in detectIn) string { return in.Text }, detect)
}

func transliterate(in translitIn) (translitOut, error) {
	scheme, err := translit.Parse(in.Scheme)
	if err != nil {
		return translitOut{}, err
	}
	out := translitOut{Scheme: string(scheme), Confidence: exact, Source: own("transliteration tables")}
	switch in.Direction {
	case "", "to_latin":
		out.Text = translit.ToLatin(in.Text, scheme)
	case "to_cyrillic":
		r, err := translit.ToCyrillic(in.Text, scheme)
		if err != nil {
			return translitOut{}, err
		}
		out.Text, out.Ambiguities, out.Confidence = r.Text, r.Ambiguities, high
		if n := len(r.Ambiguities); n > 0 {
			out.Confidence = medium
			if n > maxAmbiguities {
				out.Ambiguities, out.More = r.Ambiguities[:maxAmbiguities], n-maxAmbiguities
			}
		}
		if r.Foreign > 0 {
			out.Confidence = low
			out.Note = "some letters do not belong to this scheme; the text may be written in another one, without the marks of ö, ü, ñ, or in another language"
		}
	default:
		return translitOut{}, errors.New("direction must be to_latin or to_cyrillic")
	}
	return out, nil
}

// maxAmbiguities keeps one answer readable: a long text has thousands.
const maxAmbiguities = 100

func number(in numberIn) (wordsOut, error) {
	o := numwords.Options{OmitOne: in.OmitOne}
	text := strings.TrimSpace(string(in.Number))
	if in.Kind == "money" {
		text = strings.TrimSpace(strings.TrimSuffix(text, "сом"))
	}
	d, err := numwords.ParseDecimal(text)
	if err != nil {
		return wordsOut{}, err
	}
	switch in.Kind {
	case "", "cardinal":
		text, err = d.Spell(o)
	case "money":
		text, err = d.Money(o)
	case "ordinal":
		if d.Negative || d.Frac != "" {
			return wordsOut{}, errors.New("an ordinal must be a whole number, zero or greater")
		}
		text, err = numwords.Ordinal(d.Int, o)
	default:
		return wordsOut{}, errors.New("kind must be cardinal, ordinal or money")
	}
	return wordsOut{Text: text, Source: own("number rules")}, err
}

func date(in dateIn) (wordsOut, error) {
	style, err := datewords.ParseStyle(in.Style)
	if err != nil {
		return wordsOut{}, err
	}
	grammar, err := datewords.ParseCase(in.Case)
	if err != nil {
		return wordsOut{}, err
	}
	if in.Date == "" && in.Time == "" {
		return wordsOut{}, errors.New("give a date, a time or both")
	}
	if in.Date == "" && grammar != datewords.Nominative {
		return wordsOut{}, errors.New("case " + strconv.Quote(in.Case) + " applies to dates only")
	}
	if in.Spoken && (style != datewords.Words || in.Time == "") {
		return wordsOut{}, errors.New("spoken needs a time and style words")
	}
	o := datewords.Options{Style: style, Case: grammar, OmitOne: in.OmitOne, Spoken: in.Spoken}
	out := wordsOut{Source: own("date rules")}
	if in.Date != "" {
		if out.Text, err = datewords.Date(in.Date, o); err != nil {
			return wordsOut{}, err
		}
	}
	if in.Time != "" {
		t, err := datewords.Time(in.Time, o)
		if err != nil {
			return wordsOut{}, err
		}
		if out.Text != "" {
			out.Text += ", "
		}
		if in.Spoken {
			left, err := datewords.TimeLeft(in.Time)
			if err != nil {
				return wordsOut{}, err
			}
			if left != "" {
				out.Variants = []string{out.Text + left}
			}
		}
		out.Text += t
	}
	return out, nil
}

func detect(in detectIn) (detectOut, error) {
	r := langid.Detect(in.Text)
	out := detectOut{
		Language: r.Language, Shares: r.Shares, Words: r.Words, Confidence: low,
		Source: own("language rules"),
	}
	if out.Shares == nil {
		out.Shares = []langid.Share{}
	}
	switch {
	case r.Language == langid.Unknown:
	case r.Evidence >= 5 && 2*r.Evidence >= r.Words:
		out.Confidence = high
	case r.Evidence >= 2:
		out.Confidence = medium
	}
	return out, nil
}
