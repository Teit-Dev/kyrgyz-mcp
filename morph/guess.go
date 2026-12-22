package morph

import (
	"strings"
	"unicode/utf8"
)

// Endings by the vowel they follow: the wide vowel (а, е, о, ө) and the narrow
// one (ы, и, у, ү).
var harmony = map[rune][2]string{
	'а': {"а", "ы"}, 'ы': {"а", "ы"}, 'я': {"а", "ы"},
	'е': {"е", "и"}, 'и': {"е", "и"}, 'э': {"е", "и"},
	'о': {"о", "у"}, 'ё': {"о", "у"},
	'у': {"а", "у"}, 'ю': {"а", "у"},
	'ө': {"ө", "ү"}, 'ү': {"ө", "ү"},
}

const (
	voiceless = "пфктсшчхщ"
	voiced    = "бвгдзж"
	resonant  = "лмнңрй"
)

// GuessNoun declines a noun or a name that is not in the data by the rules of
// vowel harmony, without possessive endings. The rules are regular, but
// borrowed words have exceptions, so the result must be shown as a guess. It
// returns false where the rules give no sure answer: abbreviations, ц, ь after
// a back vowel, borrowed words such as факт, possessive forms, words without a vowel.
func GuessNoun(lemma, number, grammaticalCase string) (Form, bool) {
	low := strings.ToLower(lemma)
	stem := lemma
	if s, ok := strings.CutSuffix(low, "ь"); ok { // Асель: Аселге
		low, stem = s, strings.TrimSuffix(strings.TrimSuffix(lemma, "ь"), "Ь")
		if at := strings.LastIndexAny(low, "аеёиоөуүыэюя"); at < 0 || !strings.ContainsAny(low[at:], "еиэөү") {
			return Form{}, false
		}
	}
	for _, end := range []string{"кт", "кс", "ск", "сы", "си", "су", "сү"} { // факт: фактынын; сүрөсү: сүрөсүнө
		if strings.HasSuffix(low, end) {
			return Form{}, false
		}
	}
	last, _ := utf8.DecodeLastRuneInString(low)
	at := strings.LastIndexAny(low, "аеёиоөуүыэюя")
	if at < 0 || IsAbbreviation(lemma) || strings.Contains(low, " ") {
		return Form{}, false
	}
	v, _ := utf8.DecodeRuneInString(low[at:])
	wide, narrow := harmony[v][0], harmony[v][1]
	form := stem
	if number == "singular" && grammaticalCase == "nominative" {
		form = lemma
	}
	if number == "plural" {
		switch {
		case harmony[last] != [2]string{} || last == 'р' || last == 'й':
			form += "л"
		case strings.ContainsRune(voiceless, last):
			form += "т"
		case strings.ContainsRune(voiced+resonant, last):
			form += "д"
		default:
			return Form{}, false
		}
		form += wide + "р"
		last = 'р'
		if wide == "о" {
			narrow = "у"
		} else if wide == "а" {
			narrow = "ы"
		}
	} else if number != "singular" {
		return Form{}, false
	}
	vowel, hard := harmony[last] != [2]string{}, strings.ContainsRune(voiceless, last)
	if !vowel && !hard && !strings.ContainsRune(voiced+resonant, last) {
		return Form{}, false
	}
	pick := func(afterVowel, afterVoiced, afterVoiceless string) string {
		switch {
		case vowel:
			return afterVowel
		case hard:
			return afterVoiceless
		}
		return afterVoiced
	}
	switch grammaticalCase {
	case "nominative":
	case "genitive":
		form += pick("н", "д", "т") + narrow + "н"
	case "dative":
		form += pick("г", "г", "к") + wide
	case "accusative":
		form += pick("н", "д", "т") + narrow
	case "locative":
		form += pick("д", "д", "т") + wide
	case "ablative":
		form += pick("д", "д", "т") + wide + "н"
	default:
		return Form{}, false
	}
	return Form{Number: number, Case: grammaticalCase, Form: form}, true
}
