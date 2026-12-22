package langid

import "testing"

func TestDetect(t *testing.T) {
	for _, c := range []struct{ lang, text string }{
		{Kyrgyz, "Кыргызстандын борбору Бишкек шаары."},
		{Kyrgyz, "Бүгүн аба ырайы жакшы болот."},
		{Kyrgyz, "Саламатсызбы! Мага жардам керек."},
		{Kyrgyz, "Балдар мектепке барышты, анан үйгө келишти."},
		{Kyrgyz, "Мен китеп окуп жатам"},
		{Russian, "Столица Кыргызстана находится в городе Бишкек."},
		{Russian, "Сегодня хорошая погода, и мы идём гулять."},
		{Russian, "Мне нужна ваша помощь"},
		{Russian, "Сколько стоит доставка?"},
		{Russian, "Президент подписал закон"},
		{Kyrgyz, "Акча барбы?"},
		{Kazakh, "Мен үйге бардым"},
		{Kyrgyz, "Мен үйгө бардым"},
		{Kazakh, "Қазақстанның астанасы Астана қаласы."},
		{Kazakh, "Бүгін ауа райы жақсы болады."},
		{Uzbek, "Ўзбекистон пойтахти Тошкент шаҳри."},
		{Uzbek, "Бугун ҳаво яхши бўлади."},
		{Uzbek, "O'zbekiston poytaxti Toshkent shahri va bu juda yaxshi."},
		{English, "The capital of the country is a beautiful city."},
		{Unknown, ""}, {Unknown, "2027 !!!"}, {Unknown, "Zürich Wien"},
	} {
		if r := Detect(c.text); r.Language != c.lang {
			t.Errorf("%q: got %s, want %s (%+v)", c.text, r.Language, c.lang, r)
		}
	}
}

func TestMixed(t *testing.T) {
	r := Detect("Саламатсызбы, мага бүгүн эртең менен керек, потому что я уже еду на работу")
	got := map[string]int{}
	total := 0
	for _, s := range r.Shares {
		got[s.Language] = s.Words
		total += s.Words
	}
	if total != r.Words || got[Kyrgyz] < 5 || got[Russian] < 7 {
		t.Errorf("got %+v", r)
	}
}
