# Kyrgyz morphology data

`analyser.att.gz` and `generator.att.gz` are finite-state transducers in the AT&T text format, compiled from a modified version of [Apertium Kyrgyz](https://github.com/apertium/apertium-kir), commit `c5d15a1181eabc0b8dbf96290dafce8bad5b6232` (5 July 2026).

- **License:** GNU General Public License version 3, see `COPYING`
- **Authors:** see `AUTHORS`
- **Source code:** `morphology/source` on the `data` branch of https://github.com/Teit-Dev/kyrgyz-mcp
- **Changes:** on 22 December 2026 TEIT DEV added about 5 190 words, listed in `morphology/extra.lexc` on the same branch under the same license. `build/induce.py` found them in the MADLAD-400 corpus by their regular forms; most have not been checked by a person. It also corrected some forms: фактылар, актылар, продуктулар instead of фактилер, актилер, продуктилер; пункттар, контракттар; убактысы and бактысы instead of убакты; спектаклдер, ансамбли. The changed lines of `apertium-kir.kir.lexc` are marked TEIT DEV
- **How to build:** `build/morphology.sh` on the same branch

If you use the data in research, cite: Washington, J., Ipasov, M., Tyers, F. (2012). A finite-state morphological transducer for Kyrgyz. LREC 2012.
