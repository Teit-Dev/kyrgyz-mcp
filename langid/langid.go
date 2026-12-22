// Package langid tells Kyrgyz from Russian, Kazakh, Uzbek and English, word by
// word. It uses only letters, function words and endings, no trained model, so
// short or neutral phrases are reported as unknown instead of being guessed.
package langid

import (
	"sort"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Language codes returned by Detect.
const (
	Kyrgyz  = "ky"
	Russian = "ru"
	Kazakh  = "kk"
	Uzbek   = "uz"
	English = "en"
	Unknown = "und"
)

var languages = []string{Kyrgyz, Russian, Kazakh, Uzbek, English}

// Share is the part of the words attributed to a language.
type Share struct {
	Language string  `json:"language"`
	Share    float64 `json:"share" jsonschema:"part of all words, from 0 to 1"`
	Words    int     `json:"words"`
}

// Result of Detect.
type Result struct {
	Language string  // main language, or Unknown
	Shares   []Share // largest first
	Words    int     // words in the text
	Evidence int     // words that point to a language by themselves
}

type scores [5]int

const (
	ky = iota
	ru
	kk
	uz
	en
)

var functionWords = [5]string{
	ky: `жана менен үчүн эмес болуп болгон деп бул ушул ошол бар жок эле экен дагы
		кийин чейин боюнча тууралуу мен сен сиз биз алар анын менин сенин биздин кандай
		эмне качан кайда ким канча керек болот кылуу кылып барбы жокпу барды келди берди алды эми азыр бүгүн эртең кечээ
		рахмат салам саламатсызбы жакшы өтө абдан бирок анткени себеби же`,
	ru: `и в не на что с как это по но из у за от так для вы мы он она они его её их
		я ты был была было были быть есть нет да или если уже только ещё при до со то
		же бы к о об во ко мне меня вас нас сегодня завтра спасибо привет здравствуйте
		хорошо очень можно нужно где когда кто почему потому сколько стоит пожалуйста
		который которая которые этот эта эти этого этом такой там тут здесь сейчас надо
		будет будут может могут чтобы чем нам нами вам мной тебя тебе себя свой свои всё все
		всех ничего никто даже тоже также после перед между без под над через год года лет
		день время человек люди новый новая большой более менее первый закон договор`,
	kk: `және мен үшін емес деген бұл осы сол бар жоқ еді екен тағы кейін дейін туралы
		сен сіз біз олар оның менің қандай не қашан қайда кім қанша керек болады қазір
		бүгін ертең кеше рахмет сәлем жақсы өте бірақ өйткені немесе`,
	uz: `ва билан учун эмас бўлиб бўлган деб бу шу ўша бор йўқ эди экан яна кейин ҳақида
		мен сен сиз биз улар унинг менинг қандай нима қачон қаерда ким қанча керак
		бўлади ҳозир бугун эртага кеча раҳмат салом яхши жуда лекин чунки ёки
		va bilan uchun emas bu shu bor yo'q edi ekan yana keyin haqida men sen siz biz
		ular uning mening qanday nima qachon qayerda kim qancha kerak bo'ladi hozir
		bugun ertaga kecha rahmat salom yaxshi juda lekin chunki yoki`,
	en: `the and of to in is are was were be been it that this with for on as at by an
		from or not you we they he she his her i my your our have has had do does will
		would can could what when where who how why hello thanks please a`,
}

var endings = [5][]string{
	ky: {"дын", "дин", "дун", "дүн", "нын", "нин", "нун", "нүн", "тын", "тин", "тун", "түн",
		"лар", "лер", "лор", "лөр", "дар", "дер", "дор", "дөр", "тар", "тер", "тор", "төр",
		"ган", "ген", "гон", "гөн", "ыбыз", "ибиз", "ып", "ип", "уп", "үп",
		"ына", "ине", "уна", "үнө", "ында", "инде", "унда", "үндө", "дан", "ден", "тан", "тен",
		"тык", "тик", "дык", "дик", "птыр", "птир", "птур", "птүр", "дай", "дей"},
	// Endings that Kyrgyz words also have (бала, Кошой, чечими) are left out.
	ru: {"ого", "его", "ому", "ему", "ыми", "ться", "тся", "ение", "ания", "ений",
		"ости", "ость", "ать", "ить", "еть", "ешь", "ишь", "ый",
		"ое", "ые", "ую", "ах", "ях", "ами", "ями", "ов", "ев"},
	kk: {"дың", "дің", "ның", "нің", "тың", "тің"},
	uz: {"нинг", "ning", "лик", "lik", "лар", "lar", "даги", "dagi", "моқ", "moq"},
	en: {"ing", "tion", "ed", "ly", "ness", "ment"},
}

var dictionary = func() map[string]scores {
	m := map[string]scores{}
	for l, list := range functionWords {
		for _, w := range strings.Fields(list) {
			s := m[w]
			s[l] = 4
			m[w] = s
		}
	}
	return m
}()

// Detect finds the language of the text and the share of each language in it.
func Detect(text string) Result {
	words := split(text)
	all := make([]scores, len(words))
	var total scores
	evidence := 0
	for i, w := range words {
		all[i] = score(w)
		if best(all[i]) >= 0 {
			evidence++
		}
		for l, v := range all[i] {
			total[l] += v
		}
	}

	counts := map[string]int{}
	for i, w := range words {
		counts[decide(all, i, total, isLatin(w))]++
	}

	r := Result{Language: Unknown, Words: len(words), Evidence: evidence}
	for _, l := range append(languages[:len(languages):len(languages)], Unknown) {
		if n := counts[l]; n > 0 {
			r.Shares = append(r.Shares, Share{l, float64(n) / float64(len(words)), n})
		}
	}
	sort.SliceStable(r.Shares, func(i, j int) bool { return r.Shares[i].Words > r.Shares[j].Words })
	for _, s := range r.Shares {
		if s.Language != Unknown {
			r.Language = s.Language
			break
		}
	}
	return r
}

// decide picks the language of word i: by its own evidence, then by its
// nearest neighbours in the same script, then by the whole text.
func decide(all []scores, i int, total scores, latin bool) string {
	own := all[i]
	if b := best(own); b >= 0 {
		return languages[b]
	}
	fits := func(l int) bool {
		if latin {
			return l == uz || l == en
		}
		return l != en
	}
	// On a tie between related languages the rest of the text decides.
	if top := maxOf(own); top > 0 {
		pick := -1
		for l, v := range own {
			if v == top && total[l] > 0 && (pick < 0 || total[l] > total[pick]) {
				pick = l
			}
		}
		if pick >= 0 {
			return languages[pick]
		}
	}
	for d := 1; d <= 3; d++ {
		for _, j := range []int{i - d, i + d} {
			if j >= 0 && j < len(all) {
				if b := best(all[j]); b >= 0 && fits(b) {
					return languages[b]
				}
			}
		}
	}
	if b := best(total); b >= 0 && fits(b) {
		return languages[b]
	}
	return Unknown
}

// best returns the only top language, or -1 when there is none or a tie.
func best(s scores) int {
	top, at := 0, -1
	for l, v := range s {
		if v > top {
			top, at = v, l
		} else if v == top {
			at = -1
		}
	}
	return at
}

func maxOf(s scores) int {
	m := 0
	for _, v := range s {
		m = max(m, v)
	}
	return m
}

func score(w string) scores {
	s := dictionary[w]
	for l, list := range endings {
		for _, e := range list {
			if strings.HasSuffix(w, e) && len(w) > len(e)+2 {
				s[l]++
				break
			}
		}
	}
	has := func(set string) bool { return strings.ContainsAny(w, set) }
	switch {
	case has("ўҳ"):
		s[uz] += 6
	case has("әұіһ"):
		s[kk] += 6
	case has("қғ"):
		s[kk] += 3
		s[uz] += 3
	case has("өүң"):
		s[ky] += 3
		s[kk] += 2
	}
	// Rounded vowels spread in Kyrgyz: үйгө, but үйге in Kazakh.
	if unspread(w) {
		s[kk] += 3
	}
	if has("щъ") {
		s[ru] += 2
	}
	// Long vowels are written double in Kyrgyz, but not in Kazakh or Uzbek.
	for _, v := range []string{"аа", "оо", "уу", "ээ", "өө", "үү"} {
		if strings.Contains(w, v) {
			s[ky] += 3
			break
		}
	}
	if strings.Contains(w, "o'") || strings.Contains(w, "g'") {
		s[uz] += 3
	}
	return s
}

// unspread reports whether е follows ө or ү in the next syllable.
func unspread(w string) bool {
	rounded := false
	for _, r := range w {
		switch {
		case r == 'ө' || r == 'ү':
			rounded = true
		case r == 'е' && rounded:
			return true
		case strings.ContainsRune("аеёиоуыэюя", r):
			rounded = false
		}
	}
	return false
}

func isLatin(w string) bool {
	for _, r := range w {
		return unicode.Is(unicode.Latin, r)
	}
	return false
}

func split(text string) []string {
	text = strings.ToLower(norm.NFC.String(text))
	text = strings.NewReplacer("’", "'", "‘", "'", "ʻ", "'", "ʼ", "'", "`", "'").Replace(text)
	var out []string
	for _, w := range strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) && r != '\'' }) {
		if w = strings.Trim(w, "'"); w != "" {
			out = append(out, w)
		}
	}
	return out
}
