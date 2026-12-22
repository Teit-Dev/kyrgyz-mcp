"""Takes English entries with translations into Kyrgyz from the raw data of
kaikki.org (https://kaikki.org/dictionary/raw-wiktextract-data.jsonl.gz).

Usage: gzip -dc RAW.jsonl.gz | translations.py > EN_TRANSLATIONS.jsonl
"""
import json, sys

for line in sys.stdin:
    if '"ky"' not in line:
        continue
    x = json.loads(line)
    if x.get("lang_code") != "en":
        continue
    found = x.get("translations", []) + [t for s in x.get("senses", []) for t in s.get("translations", [])]
    found = [{"word": t["word"], "sense": t.get("sense", "")} for t in found if t.get("lang_code", t.get("code")) == "ky" and t.get("word")]
    if found:
        print(json.dumps({"word": x["word"], "pos": x.get("pos"), "tr": found}, ensure_ascii=False))
