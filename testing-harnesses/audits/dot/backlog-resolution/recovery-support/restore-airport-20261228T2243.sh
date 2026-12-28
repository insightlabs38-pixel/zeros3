#!/usr/bin/env bash
set -euo pipefail
base=/workspace/scratch/59970b1bf780;file="$base/zs-alp-actual3175/airports.csv"
if ! test -f "$file";then mkdir -p "$(dirname "$file")";curl -fLsS --max-time 30 https://raw.githubusercontent.com/vega/vega-datasets/d6242eb1a61366ad9a1ff8ad6b7a50680bf3d171/data/airports.csv -o "$file";fi
test "$(git hash-object "$file")" = 114c202bcc6784c8358b54f9ef152c54ec6c5fba
test "$(sha256sum "$file"|cut -d' ' -f1)" = caeb10d97cf2946792f7f2b4e28b692c655bb6c5f0a8e048ea3625b538266dd3
