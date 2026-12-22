# Kyrgyz dictionary data

`entries.jsonl.gz` has Kyrgyz words with Russian and English glosses, `translations.jsonl.gz` has Russian and English words with Kyrgyz translations. Pairs marked `"source":"wikipedia"` are article titles, those marked `"source":"teit.dev"` were added by TEIT DEV (about 1 400 pairs for the most frequent words, not yet reviewed by a native speaker), the rest is from Wiktionary.

- **License:** [Creative Commons Attribution-ShareAlike 4.0](https://creativecommons.org/licenses/by-sa/4.0/)
- **Authors:** contributors of the [English](https://en.wiktionary.org) and [Russian](https://ru.wiktionary.org) Wiktionary. The history of the page of each word lists its authors. Article titles: contributors of the [Kyrgyz Wikipedia](https://ky.wikipedia.org), dumps of December 2026.
- **Extracted by:** [kaikki.org](https://kaikki.org) with [Wiktextract](https://github.com/tatuylonen/wiktextract) (Ylonen, 2022), downloaded on 22 December 2026
- **Changes:** only Kyrgyz words were kept; pages of inflected forms, etymologies and other details were left out; glosses were shortened; obvious misspellings and a few wrong translations were corrected or left out (lists in `build/dictionary.py`). From Wikipedia, only titles made of ordinary Kyrgyz words were taken, without people, films and small places. See `build/dictionary.py` and `build/wikipedia.py` on the `data` branch of https://github.com/Teit-Dev/kyrgyz-mcp.
