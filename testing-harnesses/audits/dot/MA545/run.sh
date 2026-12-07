#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma545"; prev="$d/ma540"
exec 9>"$d/.small-native-compiler.lock";flock 9
(cd "$prev/raw";sha256sum -c binaries.sha256)
mkdir -p "$o/native"
test -s "$o/native/zeros3.go" || cp -al "$prev/native/." "$o/native/"
cd "$o/native";sha256sum -c "$prev/raw/source.sha256"
cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
git apply --no-index --check "$o/code/ma545-layout-field-view.patch"
git apply --no-index "$o/code/ma545-layout-field-view.patch"
sha256sum zeros3.go > "$o/raw/before-id.sha256"
cp "$o/code/ma537_segment_layout_test.go" .
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data" MA504_INPUT="$d/ma504/data"
go="$d/toolchain/go/bin/go"
ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
sha256sum zeros3.go >"$o/raw/source.sha256"
"$go" test -c -o "$o/raw/native.test" >"$o/raw/compile.log" 2>&1
(cd "$o/raw";sha256sum native.test)> "$o/raw/binary.sha256"
"$go" tool objdump -s '^zeros3\.\(\*repPQdecoder\)\.pagePrep$' "$o/raw/native.test" | grep -m1 -E 'SUBQ.*SP' >"$o/raw/stack.txt" || test -s "$o/raw/stack.txt"
"$o/raw/native.test" -test.run '^(TestDF45ProducerIdentity|TestMA486RecipeIdentity|TestMA537Layouts|TestMA524PlainValueCapacity|TestRepParquetParallelReplayIsExact|TestMA504MultiblockExtent)$' -test.v -test.count=1 >"$o/raw/exact.log" 2>&1
for k in base compact native alias alias native compact base;do
 case "$k" in
 base|alias) dir="$prev/base"; bin="$prev/raw/base.test";;
 compact) dir="$prev/native"; bin="$prev/raw/native.test";;
 native) dir="$o/native"; bin="$o/raw/native.test";;
 esac
 cd "$dir"
 GOMAXPROCS=1 "$bin" -test.run '^TestMA522PhysicalProjection$/^(har-16-uncompressed[.]parquet|har-128-zstd[.]parquet|har-561-uncompressed[.]parquet|gisette-dict-256-snappy-v1[.]parquet|gisette-dict-1024-snappy-v2[.]parquet)$' -test.v -test.count=1 >>"$o/raw/$k.bench.log" 2>&1
done
python3 "$o/code/summarize.py" "$o/raw" MA522 > "$o/raw/summary.tsv"
