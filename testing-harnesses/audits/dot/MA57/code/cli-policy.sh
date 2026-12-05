#!/bin/bash
set -euo pipefail
tool=${1:?standalone engine};src=${2:?DF24 native fixture};mode=${3:?stock|selected|composed}
a=$(mktemp -d "$PWD/tmp/cli-cold.XXXXXXXX");b=$(mktemp -d "$PWD/tmp/cli-warm.XXXXXXXX")
trap 'rm -rf -- "$a" "$b"' EXIT
cp -a "$src"/. "$a/";cp -a "$src"/. "$b/"
common=(authority optimize -profile archive -order oldest -read-weight 20 -max-bases 3)
export ZEROS3_CHUNK_CACHE_MIB=0 GOMAXPROCS=2
"$tool" "${common[@]}" -store "$a" -whole-read-weight=-1 >"raw/cli-$mode-cold.json" 2>"raw/cli-$mode-cold.err"
"$tool" "${common[@]}" -store "$b" -whole-read-weight=3 >"raw/cli-$mode-prime.json" 2>"raw/cli-$mode-prime.err"
"$tool" "${common[@]}" -store "$b" -whole-read-weight=-1 >"raw/cli-$mode-warm.json" 2>"raw/cli-$mode-warm.err"
python3 code/cli-compare.py "$mode" >"raw/cli-$mode-differences.txt"
