#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1")
go=$(realpath "$2")
scratch=$(realpath -m "$3")
ref=$4
here=$(cd "$(dirname "$0")" && pwd)
pin=923d85ad260e35c603cdb0a66255267dc7682605
mkdir -p "$scratch"
cd "$scratch"
cp "$here"/* .
export GOCACHE="$PWD/cache"
"$go" version|grep -q ' go1.27.0 '
git -C "$repo" show "$pin:zeros3.go" >base.go.txt
[[ "$(sha256sum base.go.txt|cut -d' ' -f1)" == 1bcf2c86335c546006a95e2db044c9c12505aa8360fb940c9c9bef6db7b324c0 ]]
bash build.sh "$go" stock all digest stat bounds scanbuf scanonce
bash screen.sh
bash extra.sh "$go"
flags=$(cat selected-flags.txt)
bash patch.sh "$go" "$flags"
cmp patches/selected.stack.patch "$here/../patches/selected.stack.patch"
bash final.sh "$repo" "$go" "$flags"
bash cumulative.sh "$repo" "$go" "$ref"
bash fixed.sh
for phase in snap journal extra right;do
 python3 summary.py "$phase" >"$phase.tsv"
done
