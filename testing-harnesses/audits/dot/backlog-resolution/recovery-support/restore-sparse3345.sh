#!/usr/bin/env bash
set -euo pipefail
base=/workspace/scratch/59970b1bf780/zs-sparse3345;mkdir -p "$base"
for name in kos nips;do if ! test -f "$base/$name.gz";then curl -fLsS --max-time 90 "https://archive.ics.uci.edu/ml/machine-learning-databases/bag-of-words/docword.$name.txt.gz" -o "$base/$name.gz";fi;done
(cd "$base";printf '%s\n' '6439c39f2fccb4876563e4b4c9628974d8ccbeada43d661292a5024911389e30  kos.gz' 'd45f9f7ceeadf118117e14346f018273007b765593a4dbe02915d37a1faa58b7  nips.gz'|sha256sum -c)
