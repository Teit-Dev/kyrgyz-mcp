# kyrgyz-mcp data

This branch holds the data packages for [kyrgyz-mcp](https://github.com/Teit-Dev/kyrgyz-mcp). It is separate from the code because the licenses differ: the code is Apache-2.0, the data are not.

| Package | Contents | License |
|---|---|---|
| `morphology` | Analyser and generator of word forms, from Apertium Kyrgyz with added words | GPL-3.0 |
| `dictionary` | Kyrgyz words with Russian and English translations, from Wiktionary and Wikipedia | CC BY-SA 4.0 |

Install them with `kyrgyz-mcp data install`. Tags `data-v*` never move, because the program checks each package against a checksum.

Scripts in `build/` recreate the packages from their sources.
