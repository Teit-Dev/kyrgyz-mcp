"""Finds words that the morphology does not know but the corpus uses regularly.

Usage: induce.py FREQ.tsv   (word, count, documents, capitalized, known 0/1)
A word becomes a noun or a verb only if at least four of its regular forms
occur in the corpus. Words from chosen.txt are added as they are. Prints lexc
entries.
"""
import re, sys
from pathlib import Path

LOW = {**dict.fromkeys("аыяую", "а"), **dict.fromkeys("оё", "о"), **dict.fromkeys("еиэ", "е"), **dict.fromkeys("өү", "ө")}
HIGH = {**dict.fromkeys("аыя", "ы"), **dict.fromkeys("оёую", "у"), **dict.fromkeys("еиэ", "и"), **dict.fromkeys("өү", "ү")}
VOICELESS = set("пфктсшщхцч")


def forms(w):
    vowels = [c for c in w if c in LOW]
    if not vowels:
        return None
    a, i, last = LOW[vowels[-1]], HIGH[vowels[-1]], w[-1]
    if last in LOW:
        l, n, d, g = "л", "н", "д", "г"
    elif last in VOICELESS:
        l, n, d, g = "т", "т", "т", "к"
    else:
        l, n, d, g = ("л" if last in "рй" else "д"), "д", "д", "г"
    return {"pl": w + l + a + "р", "gen": w + n + i + "н", "acc": w + n + i, "dat": w + g + a, "loc": w + d + a, "abl": w + d + a + "н"}


# Left out after reading the list: misspellings, names and cut words.
SKIP = set("""анжелика шуркуя манчес полиэс неля депут масе картөшкө министир исскуство сьемка
сьемкалоо биримдигибиз тийбестик теке мите өлкөлүк талиб канадалык жапониялык ысрайылдык кавказдык
испандык секунд спектаклдер көзкараш энбелги амондук чыкый тескөө кург кримчөйрө комментариев женев обьект көйго
бойомочулук боемочулук обьекти налог комната контора огород порода пособие пособия расписание картина доска
глава художник министерство дедовщина список участка участок точка открытка сырьё звено ячейка кухня кнопка койка коробка обком
зарна мандем создуктуру создуктуруу электрик электроэнергия карлик мейкин стрит алектенген аттанган неберелерим курактагы салбурун
денсоолук тийбестик үйбүлө үйбүлөлүк кайнежем обьективдүү канааттандыраарлык жаткандырсыз турганчалык дегенчелик алектенесиз
эшиттик аракеттендик токтолдук күйдүлүк үлгүрдүк өзгөндүк жалалабаддык бантик пирожки исскуство съемка улгайган чыкый талаачылык
жмклар ммклар компани мобайл головной новичок верный компаньон хипик таджикистан беларусия беларуссия белорусия анжиян анжиан
атбашы карабалта каракулжа ташкөмүр жалалабад сырдарыя каракече алатоо петровка
убакты бакты факты отчеттор отчеттер волонтерлор артис блен женева жанданды баштаар бербөө болтурбоо кылбоо көрсөтпөө кетпөө
жабыркаган сындаган чеккен чалдыккан баарлаштык даярдандык тактадык катуулатуу видеокайрылуу турулуу жардамысыз уруксатысыз
макулдугусуз чечимисиз бирисиз жарыгысыз четтөөлөрсүз ойун ыссык күнөлүү областык дуйшеев терракт барандуу жылытаарлык
көзкарандысыз үйбүлөлүк жанды карлик крыша ящик мусор обзор губка настройка дело вино твит""".split())
SWAP = {"о": "ө", "у": "ү", "н": "ң", "ө": "о", "ү": "у", "ң": "н"}


def noun_class(w, n):
    """N6 for words like продукт: продуктулар, not продукттар."""
    if re.search(r"[бвгджзйклмнпрстфхцчшщ]{2}$", w) and forms(w):
        plain = sum(n.get(forms(w)[k], 0) for k in ("pl", "acc"))
        high = HIGH[[c for c in w if c in LOW][-1]]
        for v in {high, "у" if high == "ы" else high}:
            if sum(n.get(forms(w + v)[k], 0) for k in ("pl", "acc")) > max(20, plain / 2):
                return {"ы": "N6Y", "у": "N6U"}.get(v, "N6")
    return "N-INFL"


def verb_forms(w):
    vowels = [c for c in w if c in LOW]
    if not vowels:
        return None
    a, i, last = LOW[vowels[-1]], HIGH[vowels[-1]], w[-1]
    d, g = ("т", "к") if last in VOICELESS else ("д", "г")
    f = [w + d + i, w + g + a + "н", w + "с" + a, w + g + a + "нд" + HIGH[a] + "г" + HIGH[a]]
    if last in LOW:
        return f + [w + "п", w + "йт", w[:-1] + {"а": "оо", "о": "оо", "е": "өө", "ө": "өө"}.get(last, last * 2)]
    return f + [w + i + "п", w + a + "т", w + ("уу" if a in "ао" else "үү")]


def misspelled(w, c, n, known):
    """True if another choice of о/ө, у/ү, н/ң gives a more frequent known word."""
    at = [i for i, x in enumerate(w) if x in SWAP]
    if len(at) > 8:
        return True
    for mask in range(1, 1 << len(at)):
        x = list(w)
        for b, i in enumerate(at):
            if mask >> b & 1:
                x[i] = SWAP[x[i]]
        x = "".join(x)
        if n.get(x, 0) > c / 4 and (known.get(x) or n[x] > 3 * c):
            return True
    return False


def near_known(w, c, n, known):
    """True if a much more frequent known word differs by one letter."""
    abc = "абвгдеёжзийклмнңоөпрстуүфхцчшщъыьэюя"
    for i in range(len(w) + 1):
        for x in [w[:i] + w[i + 1:]] + [w[:i] + a + w[i + d:] for a in abc for d in (0, 1)]:
            if x != w and known.get(x) and n[x] > 25 * c and len(x) > 4:
                return True
    return False


def main(path):
    n, caps, known = {}, {}, {}
    for line in open(path, encoding="utf8"):
        w, c, _, k, y = line.rstrip("\n").split("\t")
        n[w], caps[w], known[w] = int(c), int(k), y == "1"
    found = {}
    for w, c in n.items():
        if known[w] or c < 120 or len(w) < 4 or "-" in w or re.search(r"[ьъ]$|(ган|ген|гон|гөн|кан|кен|кон|көн)$", w):
            continue
        f = forms(w)
        if not f:
            continue
        hits = {k: n.get(x, 0) for k, x in f.items()}
        good = [k for k, x in hits.items() if x >= 5]
        if len(good) >= 4 and sum(hits.values()) >= 0.08 * c:
            single = re.sub(r"[лдт][аоеө]р$", "", w)
            if single != w and forms(single) and forms(single)["pl"] == w:
                if known.get(single):
                    continue
                w = single
            if w in SKIP or n.get(w + "ь", 0) > c / 20:
                continue
            if re.search(r"(ң[ыиуү]з|б[ыиуү]з)$", w):
                continue
            if not misspelled(w, c, n, known) and not near_known(w, c, n, known):
                found[w] = max(c, found.get(w, 0))
    # An inflected form of another found word is not a stem of its own.
    inflected = set()
    for w in found:
        f = forms(w)
        inflected.update(f.values())
        pl = forms(f["pl"])
        inflected.update(pl.values())
    nouns, names, adjectives = [], [], []
    for w, c in found.items():
        base = next((b for b in (w[:-1], w[:-2], w[:-3]) if b in found or known.get(b)), None)
        possessive = base and re.search(r"(сы|си|су|сү|ы|и|у|ү|м|ң|быз|биз)$", w) and w[:len(base)] == base
        if w in inflected or possessive:
            continue
        if caps.get(w, 0) > 0.6 * n.get(w, c):
            if len(w) > 4:  # shorter ones are mostly abbreviations
                names.append(w)
        else:
            nouns.append(w)
    for w, c in n.items():
        if not known[w] and c >= 150 and w not in found and caps[w] < 0.3 * c and "-" not in w and re.search(r"([дтл][ыиуү]к|[дтл](уу|үү)|с[ыиуү]з)$", w) and len(w) > 5 and not misspelled(w, c, n, known) and not near_known(w, c, n, known):
            adjectives.append(w)
    verbs = {}
    for w, c in n.items():
        if known[w] or not re.search(r"[аоеөыиуү]п$", w):
            continue
        for stem in {w[:-1], w[:-2]}:
            if len(stem) < 3 or stem[-1] in "ыиуүп":
                continue
            hits = [(n[x], x) for x in verb_forms(stem) or () if x in n and not known[x] and n[x] >= 10] if verb_forms(stem) else []
            total = sum(k for k, _ in hits)
            if len(hits) >= 4 and total >= 200:
                k, top = max(hits)
                if not misspelled(top, k, n, known) and not near_known(top, k, n, known):
                    verbs[stem] = "V-INFL-IV" if re.search(r"[лнш]$", stem) else "V-INFL-TV"
    people = {}
    for w, c in n.items():
        if not known[w] and c >= 200 and caps[w] > 0.8 * c and len(w) > 5:
            if re.search(r"(бек|бай)$", w):
                people[w] = "NP-ANT-M"
            elif re.search(r"[оеё]ва?$", w):
                if w not in SKIP:
                    people[w.removesuffix("а")] = "NP-COG-OB"
    return nouns, names, adjectives, verbs, people, n


if __name__ == "__main__":
    nouns, names, adjectives, verbs, people, n = main(sys.argv[1])
    out = {}
    for line in (Path(__file__).parent / "chosen.txt").read_text(encoding="utf8").splitlines():
        if not line.startswith("#"):
            cls, *words = line.split()
            if cls == "RAW":
                print(" ".join(words))
                continue
            out |= {(w, cls): None for w in words}
    chosen = {w for w, _ in out}
    out |= {(w, noun_class(w, n)): None for w in nouns if w not in chosen}
    for w in adjectives:
        if w not in chosen and w not in SKIP:
            # мобилдүүлүк, сабатсыздык, ишкерчилик are nouns
            abstract = re.search(r"(уу|үү|с[ыиуү]з|ч[ыиуү]|кер|кеч|кыч|гыч)[лдт][ыиуү]к$", w)
            out[w, "N-INFL" if abstract else "A3"] = None
    out |= {(w, cls): None for w, cls in verbs.items() if w not in SKIP}
    out |= {(w.capitalize(), cls): None for w, cls in people.items() if w not in SKIP}
    out |= {(w.capitalize(), "NP-AL"): None for w in names if w not in people and w.removesuffix("а") not in people}
    for w, cls in out:
        print(f"{w}:{w} {cls} ;")
