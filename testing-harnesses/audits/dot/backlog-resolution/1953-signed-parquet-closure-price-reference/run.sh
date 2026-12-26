#!/usr/bin/env bash
set -euo pipefail
[[ $# = 5 ]]
d=$(realpath "$1");stock=$(realpath "$2");stocksha=$3;new=$(realpath "$4");newsha=$5
[[ $(git hash-object "$stock") = "$stocksha" && $(git hash-object "$new") = "$newsha" ]]
work=$(mktemp -d /tmp/zs-parquet-closure-1953.XXXXXX);trap 'rm -rf "$work"' EXIT
mkdir -p "$work/src" "$d/out";export GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOTMPDIR="$work"
for arm in stock new;do
 if [[ "$arm" = stock ]];then src=$stock;else src=$new;fi
 cp "$src" "$work/src/zeros3.go";cp "$d/price_test.go" "$work/src/";cp /tmp/zs-resume/owner_helpers1467_test.go "$work/src/owner_helpers_test.go"
 (cd "$work/src";go test -c -o "$work/$arm" *.go) > "$d/out/build-$arm.txt" 2>&1
 git hash-object "$src" > "$d/out/engine-$arm.txt";sha256sum "$work/$arm" >> "$d/out/binary.sha256"
 env GOGC=90 ZS_DOT_PQ1953_EXPECT="$arm" "$work/$arm" -test.run '^TestParquetDeltaClosurePrice1953$' -test.v -test.timeout=8m > "$d/out/$arm.txt" 2>&1

done
mkdir "$work/fence"
env GOGC=90 ZS_DOT_PQ1953_FENCE_DIR="$work/fence" ZS_DOT_PQ1953_FENCE_MODE=new-create "$work/new" -test.run '^TestParquetDeltaOldReaderFence1953$' -test.v -test.timeout=3m > "$d/out/new-fence.txt" 2>&1
env GOGC=90 ZS_DOT_PQ1953_FENCE_DIR="$work/fence" ZS_DOT_PQ1953_FENCE_MODE=old-check "$work/stock" -test.run '^TestParquetDeltaOldReaderFence1953$' -test.v -test.timeout=3m > "$d/out/old-fence.txt" 2>&1
echo 0 > "$d/out/qualification.exit"
