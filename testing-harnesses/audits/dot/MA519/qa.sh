#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}
o="$d/ma519"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA492_DATA="$d/ma492/data" MA504_INPUT="$d/ma504/data"
go="$d/toolchain/go/bin/go"
test -s "$o/raw/summary.tsv"
for k in base native; do
 cd "$o/$k"
 GOMAXPROCS=1 "$o/raw/$k.test" -test.run '^TestMA492ExternalParquet$/^har-(16|561)-uncompressed[.]parquet$' -test.v -test.count=1 >"$o/raw/$k.plain-controls.log" 2>&1
done
cd "$o/native"
"$go" test -race -run '^(TestMA519UnitReaderParity|TestMA502FrameMemoryParity|TestMA504MultiblockExtent|TestB10SSTKindRanges|TestRepParquetParallelReplayIsExact)$' -v -count=1 >"$o/raw/race.log" 2>&1
"$go" vet . >"$o/raw/vet.log" 2>&1
"$go" build -o "$o/raw/ma519-alone" zeros3.go >"$o/raw/build.log" 2>&1
(cd "$o/raw";sha256sum ma519-alone)> "$o/raw/standalone.sha256"
