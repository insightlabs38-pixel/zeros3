#!/usr/bin/env bash
set -euo pipefail
[[ $# = 5 ]]
d=$(realpath "$1");stock=$(realpath "$2");stocksha=$3;new=$(realpath "$4");newsha=$5
[[ $(git hash-object "$stock") = "$stocksha" && $(git hash-object "$new") = "$newsha" ]]
work=$(mktemp -d "${TMPDIR:-/tmp}/zs-parquet-closure-1970.XXXXXX");trap 'rm -rf "$work"' EXIT
mkdir -p "$work/src" "$d/out";export GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOTMPDIR="$work"
for arm in stock new;do
 if [[ "$arm" = stock ]];then src=$stock;else src=$new;fi
 cp "$src" "$work/src/zeros3.go";cp "$d/price_test.go" "$work/src/";cp /tmp/zs-resume/owner_helpers1467_test.go "$work/src/owner_helpers_test.go"
 (cd "$work/src";go test -c -o "$work/$arm" *.go) > "$d/out/build-$arm.txt" 2>&1
 git hash-object "$src" > "$d/out/engine-$arm.txt";sha256sum "$work/$arm" >> "$d/out/binary.sha256"
 env GOGC=90 ZS_DOT_PQ1970_EXPECT="$arm" "$work/$arm" -test.run '^TestParquetDeltaClosurePrice1970$' -test.v -test.timeout=8m > "$d/out/$arm.txt" 2>&1

done
echo 0 > "$d/out/qualification.exit"
