"""Builds the dictionary package from Wiktionary extracts by kaikki.org.

Usage: dictionary.py EN_KY.jsonl RU_KY.jsonl RU_TRANSLATIONS.jsonl EN_TRANSLATIONS.jsonl WIKIPEDIA.jsonl OUT_DIR

EN_KY            Kyrgyz entries of the English Wiktionary
RU_KY            Kyrgyz entries of the Russian Wiktionary (lang_code ky)
RU_TRANSLATIONS  Russian entries that have translations into Kyrgyz
EN_TRANSLATIONS  the same for English entries
WIKIPEDIA        output of wikipedia.py

Pairs added by the project are in own.jsonl next to this script.
"""
import gzip, json, re, sys
from pathlib import Path

KY = re.compile(r"[а-яёңөү][а-яёңөү\- ]*", re.I)


# Wrong or misspelled translations in the sources, found on review: they are
# left out.
DROP = {
    ("среда", "шейшемби"), ("ручка", "жазгын"), 
    ("сидеть", "бош отуруу"), ("бабушка", "кемпир"), ("аэропорт", "абажай"),
    ("крыша", "Бам"), ("black", "негр"), ("black", "жала жабуу"), ("black", "ушактоо"), ("black", "жамандоо"),
    ("black", "жаманатты кылуу"), ("black", "каралоо"), ("river", "кол"), ("bread", "камсыздандырылуу"), ("bread", "ар"),
    ("family", "кодок"),
}


# Misspelled Kyrgyz words of the sources, each with the correction.
_fix = """жацы жаңы жацылыш жаңылыш жецилдик жеңилдик коцгуроо коңгуроо оцойлук оңойлук булчуц булчуң ойдуц ойдуң
кылу кылуу сату сатуу салу салуу жабу жабуу качу качуу айландырылу айландырылуу бышыру бышыруу
демократиялаштыру демократиялаштыруу жакырлану жакырлануу тырышу тырышуу аарчу аарчуу индустриялу индустриялуу
симметриялу симметриялуу текшерү текшерүү сурөт сүрөт сут сүт коңулу көңүлү денө дене суйүнүч сүйүнүч
куралеыздандыруу куралсыздандыруу кйдүргү күйдүргү титирее титирөө телее төлөө синди сиңди соцку соңку
компүтер компьютер нөль нөл беделдуу беделдүү кирешелуулугу кирешелүүлүгү сегизинч сегизинчи ийрү ийри
жетмиш жетимиш түркча түркчө кыргызче кыргызча башкуруучу башкаруучу жардамкөрсөтүү жардам~көрсөтүү""".split()
FIX = {a: b.replace("~", " ") for a, b in zip(_fix[::2], _fix[1::2])}


def fixed(w):
    return " ".join(FIX.get(x, x) for x in w.replace("к-тасы", "кислотасы").split(" "))


def clean(s):
    s = re.sub(r"\s*Это болванка статьи.*", "", s, flags=re.S)
    return re.sub(r"\s+", " ", s).strip(" ;,")


def entries(path, lang):
    for line in open(path, encoding="utf8"):
        x = json.loads(line)
        if not KY.fullmatch(x["word"]) or x.get("pos") == "character":
            continue
        glosses, examples = [], []
        for s in x.get("senses", []):
            if "form_of" in s or "form-of" in s.get("tags", []):
                continue  # inflected forms are the job of the morphology
            g = clean("; ".join(s.get("glosses", [])[-1:]))
            if g and g not in glosses and "alt-of" not in s.get("tags", []):
                glosses.append(g)
            for e in s.get("examples", []):
                t = clean(e.get("text", ""))
                if t and re.search("[а-яөүң]", t, re.I) and len(t) < 300:
                    examples.append({"text": t, "translation": clean(e.get("translation", e.get("english", "")))})
        if glosses:
            r = {"word": fixed(x["word"]), "pos": x.get("pos", ""), "lang": lang, "glosses": glosses}
            if examples:
                r["examples"] = [{k: v for k, v in e.items() if v} for e in examples[:3]]
            yield r


def main(en, ru, tr, en_tr, wiki, out):
    seen, rows = set(), []
    for r in [*entries(en, "en"), *entries(ru, "ru")]:
        key = json.dumps(r, ensure_ascii=False, sort_keys=True)
        if key not in seen:
            seen.add(key)
            rows.append(r)
    rows.sort(key=lambda r: (r["word"].lower(), r["word"], r["lang"]))
    pairs, have = {}, set()
    for lang, path in (("ru", tr), ("en", en_tr)):
        for line in open(path, encoding="utf8"):
            x = json.loads(line)
            for t in x["tr"]:
                w = fixed(clean(t.get("word", "")))
                if w and KY.fullmatch(w) and (x["word"].lower(), w) not in DROP:
                    p = pairs.setdefault((x["word"], lang, 0, x.get("pos") or "", clean(t.get("sense", ""))), [])
                    if w not in p:
                        p.append(w)
                        have.add((lang, x["word"].lower(), w.lower()))
    for line in open(wiki, encoding="utf8"):
        x = json.loads(line)
        if (x["lang"], x["word"].lower(), x["ky"].lower()) not in have and (x["word"].lower(), x["ky"]) not in DROP:
            p = pairs.setdefault((x["word"], x["lang"], 1, "", ""), [])
            if x["ky"] not in p:
                p.append(x["ky"])
    own = [json.loads(line) for line in (Path(__file__).parent / "own.jsonl").open(encoding="utf8")]
    out = Path(out)
    out.mkdir(parents=True, exist_ok=True)
    text = "".join(json.dumps(r, ensure_ascii=False, separators=(",", ":")) + "\n" for r in rows)
    text2 = "".join(
        json.dumps({k[1]: k[0], **({"source": "wikipedia"} if k[2] else {"pos": k[3]}), **({"sense": k[4]} if k[4] else {}), "ky": v}, ensure_ascii=False, separators=(",", ":")) + "\n"
        for k, v in sorted(pairs.items()) if v)
    text2 = "".join(json.dumps({**r, "source": "teit.dev"}, ensure_ascii=False, separators=(",", ":")) + "\n" for r in own) + text2
    for name, body in (("entries.jsonl.gz", text), ("translations.jsonl.gz", text2)):
        with open(out / name, "wb") as f, gzip.GzipFile(filename="", mode="wb", fileobj=f, compresslevel=9, mtime=0) as g:
            g.write(body.encode())
    print(len(rows), "entries,", len({r["word"].lower() for r in rows} | {w.lower() for v in pairs.values() for w in v}), "Kyrgyz words and phrases,", len(pairs), "translation records")


main(*sys.argv[1:])
