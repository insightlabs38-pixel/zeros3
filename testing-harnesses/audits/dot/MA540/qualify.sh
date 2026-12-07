#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}; o="$d/ma540"
exec 9>"$d/.small-native-compiler.lock"; flock 9
test -s "$o/raw/summary.tsv" && test -s "$o/raw/producer-summary.tsv"
cd "$o/native"
sha256sum -c "$o/raw/source.sha256"
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data" MA504_INPUT="$d/ma504/data"
go="$d/toolchain/go/bin/go"
mkdir -p "$o/raw/repeat"
n=0
for k in base native alias alias native base base alias native native alias base; do
 v="$k"; test "$k" != alias || v=base
 cd "$o/$v"
 output="$o/raw/repeat/$n-$k.log"
 if test ! -s "$output" || ! grep -q '^PASS$' "$output"; then
    GOMAXPROCS=1 "$o/raw/$v.test" -test.run '^TestMA522PhysicalProjection$/^(har-128-zstd[.]parquet|har-561-uncompressed[.]parquet|gisette-dict-256-snappy-v1[.]parquet)$' -test.v -test.count=1 >"$output" 2>&1
 fi
 n=$((n+1))
done
for k in base native alias; do printf '%s\n' "$o/raw"/repeat/*-"$k".log | sort -V | xargs cat >"$o/raw/repeat/$k.bench.log"; done
python3 "$o/code/summarize_repeat.py" "$o/raw/repeat" MA522 4 >"$o/raw/repeat/summary.tsv"
cd "$o/native"
"$go" test -race -v -run '^(TestMA537Layouts|TestMA524PlainValueCapacity|TestRepParquetParallelReplayIsExact|TestMA504MultiblockExtent|TestMA519UnitReaderParity|TestB10SSTKindRanges)$' -count=1 >"$o/raw/race.log" 2>&1
"$go" vet . >"$o/raw/vet.log" 2>&1
"$go" build -o "$o/raw/ma540-alone" zeros3.go >"$o/raw/build.log" 2>&1
(cd "$o/raw";sha256sum ma540-alone)> "$o/raw/standalone.sha256"
