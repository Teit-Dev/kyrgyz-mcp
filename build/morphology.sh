#!/bin/sh
# Builds the analyser and the generator from morphology/source.
# Needs the HFST tools (Debian and Ubuntu: apt-get install hfst).
# Usage, from the root of this branch: build/morphology.sh
set -eu
src=morphology/source
out=morphology
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
b=$src/apertium-kir.kir

# Words added by this project (build/induce.py), each to its own lexicon.
awk -v extra=morphology/extra.lexc '
    BEGIN { while ((getline l < extra) > 0) if (l !~ /^!/) {
        k = l ~ / N[-61]/ ? "Nouns" : l ~ / NP-/ ? "ProperNouns" : l ~ / V-/ ? "Verbs" : l ~ / ADV/ ? "Adverbs" : "Adjectives"
        add[k] = add[k] l "\n" } }
    { print } $1 == "LEXICON" && $2 in add { printf "%s", add[$2]; delete add[$2] }' "$b.lexc" > "$tmp/all.lexc"
grep -v 'Dir/LR' "$tmp/all.lexc" | grep -v 'Use/MT' > "$tmp/RL.lexc"
grep -v 'Dir/RL' "$tmp/all.lexc" | grep -v 'Use/MT' > "$tmp/LR.lexc"
hfst-twolc "$b.twol" -o "$tmp/twol"
hfst-twolc "$b.twoc" -o "$tmp/twoc"
hfst-twolc "$src/dev/ortho/kir-CYR.spellrelax.twol" -o "$tmp/relax"
for d in RL LR; do
    hfst-lexc "$tmp/$d.lexc" -o "$tmp/$d.lexc.hfst"
    hfst-compose-intersect -1 "$tmp/$d.lexc.hfst" -2 "$tmp/twol" | hfst-invert -o "$tmp/$d"
done
hfst-compose-intersect -1 "$tmp/RL" -2 "$tmp/twoc" | hfst-invert | hfst-fst2txt | gzip -9 -n > "$out/generator.att.gz"
hfst-compose-intersect -1 "$tmp/LR" -2 "$tmp/twoc" | hfst-invert |
    hfst-compose-intersect -1 - -2 "$tmp/relax" | hfst-invert | hfst-fst2txt | gzip -9 -n > "$out/analyser.att.gz"
ls -l "$out"/*.gz
