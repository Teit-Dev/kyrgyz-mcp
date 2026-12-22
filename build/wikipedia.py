"""Collects term pairs from article titles of the Kyrgyz Wikipedia.

Usage: wikipedia.py PAGE.sql.gz LANGLINKS.sql.gz FREQ.tsv > WIKIPEDIA.jsonl

The dumps are kywiki-latest-page and kywiki-latest-langlinks. FREQ.tsv has
word, count, documents and capitalized count. Titles about people, titles with
brackets and rare words and films
are left out, the rest would be mostly villages and rivers.
"""
import collections, gzip, json, re, sys

STR = r"'((?:[^'\\]|\\.)*)'"
KY = re.compile(r"[а-яёөүң]+(?:[ -][а-яёөүң]+){0,3}", re.I)
FOREIGN = {"ru": re.compile(r"[а-яё]+(?:[ -][а-яё]+){0,4}", re.I), "en": re.compile(r"[a-z]+(?:[ -][a-z]+){0,4}", re.I)}


def rows(path, pattern):
    pattern = re.compile(pattern)
    for line in gzip.open(path, "rt", encoding="utf8", errors="replace"):
        if m := pattern.match(line):
            yield m.groups()


def main(page, langlinks, freq):
    count, caps = {}, {}
    for line in open(freq, encoding="utf8"):
        w, c, _, k = line.split("\t")[:4]
        count[w], caps[w] = int(c), int(k)
    titles = {i: t.replace("\\'", "'").replace("_", " ") for i, t in rows(page, r"\((\d+),0," + STR + ",0,")}
    links = collections.defaultdict(dict)
    for i, lang, t in rows(langlinks, r"\((\d+),'(ru|en)'," + STR + r"\)"):
        if i in titles:
            links[i][lang] = t.replace("\\'", "'")
    for i, link in links.items():
        ky = titles[i]
        # "Гарсиа, Энди" is how the Russian Wikipedia names people.
        if not KY.fullmatch(ky) or "," in link.get("ru", ""):
            continue
        words = re.findall(r"[а-яёөүң]+", ky.lower())
        if any(count.get(w, 0) < 30 for w in words):
            continue
        first = words[0]
        name = caps[first] > 0.5 * count[first]
        # Several capitalized words, or a name without a Russian article, are names too.
        if len(words) > 1 and name and re.search(r"[ -][А-ЯЁӨҮҢ]", ky):
            continue
        # An English title in capitals over an ordinary Kyrgyz phrase is a film or a book.
        if not name and re.search(r"[ -][A-Z]", link.get("en", "")):
            continue
        for lang, t in link.items():
            if not FOREIGN[lang].fullmatch(t):
                continue
            if not name:
                rest = t[1:]
                if rest == rest.lower() and not t.endswith(" language"):
                    t = t.lower()
            print(json.dumps({"lang": lang, "word": t, "ky": ky if name else ky[0].lower() + ky[1:]}, ensure_ascii=False))


main(*sys.argv[1:])
