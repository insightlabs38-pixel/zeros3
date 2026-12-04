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
"$go" version | grep -q ' go1.27.0 '
git -C "$repo" show "$pin:zeros3.go" >base.go.txt
[[ "$(sha256sum base.go.txt|cut -d' ' -f1)" == 1bcf2c86335c546006a95e2db044c9c12505aa8360fb940c9c9bef6db7b324c0 ]]
bash build.sh "$go" stock all sorted grown
bash screen.sh
bash direct.sh "$go"
bash isolate.sh "$go"
bash native.sh "$repo" "$go" build stock window
bash native.sh "$repo" "$go" bench
bash patch.sh "$go"
cmp "$here/../patches/selected.stack.patch" patches/selected.stack.patch
bash final.sh "$repo" "$go"
python3 verify_native.py raw/native-stock.qualified.log raw/native-final.qualified.log >native-receipts.log
bash cumulative.sh "$repo" "$go" "$ref"
bash large.sh
python3 summary.py >screen.tsv
python3 summary.py snap >direct.tsv
python3 summary.py isolate >isolate.tsv
python3 summary.py slow >slow.tsv
