#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}; o="$d/ma540"
exec 9>"$d/.small-native-compiler.lock"; flock 9
test -s "$o/raw/summary.tsv" && test -s "$o/raw/producer-summary.tsv"
cd "$o/native"
sha256sum -c "$o/raw/source.sha256"
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data" MA504_INPUT="$d/ma504/data"
go="$d/toolchain/go/bin/go"
"$go" test -race -v -run '^(TestMA537Layouts|TestMA524PlainValueCapacity|TestRepParquetParallelReplayIsExact|TestMA504MultiblockExtent|TestMA519UnitReaderParity|TestB10SSTKindRanges)$' -count=1 >"$o/raw/race.log" 2>&1
"$go" vet . >"$o/raw/vet.log" 2>&1
"$go" build -o "$o/raw/ma540-alone" zeros3.go >"$o/raw/build.log" 2>&1
(cd "$o/raw";sha256sum ma540-alone)> "$o/raw/standalone.sha256"
