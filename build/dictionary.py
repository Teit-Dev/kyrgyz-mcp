"""Builds the dictionary package from Wiktionary extracts by kaikki.org.

Usage: dictionary.py EN_KY.jsonl RU_KY.jsonl RU_TRANSLATIONS.jsonl OUT_DIR

EN_KY            Kyrgyz entries of the English Wiktionary
RU_KY            Kyrgyz entries of the Russian Wiktionary (lang_code ky)
RU_TRANSLATIONS  Russian entries that have translations into Kyrgyz
"""
import gzip, json, re, sys
from pathlib import Path

KY = re.compile(r"[а-яёңөү][а-яёңөү\- ]*", re.I)


def clean(s):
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
            r = {"word": x["word"], "pos": x.get("pos", ""), "lang": lang, "glosses": glosses}
            if examples:
                r["examples"] = [{k: v for k, v in e.items() if v} for e in examples[:3]]
            yield r


def main(en, ru, tr, out):
    seen, rows = set(), []
    for r in [*entries(en, "en"), *entries(ru, "ru")]:
        key = json.dumps(r, ensure_ascii=False, sort_keys=True)
        if key not in seen:
            seen.add(key)
            rows.append(r)
    rows.sort(key=lambda r: (r["word"].lower(), r["word"], r["lang"]))
    pairs = {}
    for line in open(tr, encoding="utf8"):
        x = json.loads(line)
        for t in x["tr"]:
            w = clean(t.get("word", ""))
            if w and KY.fullmatch(w):
                p = pairs.setdefault((x["word"], x.get("pos") or "", clean(t.get("sense", ""))), [])
                if w not in p:
                    p.append(w)
    out = Path(out)
    out.mkdir(parents=True, exist_ok=True)
    text = "".join(json.dumps(r, ensure_ascii=False, separators=(",", ":")) + "\n" for r in rows)
    text2 = "".join(
        json.dumps({"ru": k[0], "pos": k[1], **({"sense": k[2]} if k[2] else {}), "ky": v}, ensure_ascii=False, separators=(",", ":")) + "\n"
        for k, v in sorted(pairs.items()))
    for name, body in (("entries.jsonl.gz", text), ("translations.jsonl.gz", text2)):
        with open(out / name, "wb") as f, gzip.GzipFile(filename="", mode="wb", fileobj=f, compresslevel=9, mtime=0) as g:
            g.write(body.encode())
    print(len(rows), "entries,", len({r["word"] for r in rows}), "words,", len(pairs), "translation records")


main(*sys.argv[1:])
