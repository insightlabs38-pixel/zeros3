#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}; o="$d/ma541"
exec 9>"$d/.small-native-compiler.lock"; flock 9
test -s "$o/raw/summary.tsv"
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA538_INPUTS="$o/input" MA534_INPUTS="$o/input" MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data" MA541_RACE_SCOPE=small
go="$d/toolchain/go/bin/go"
cd "$o/native";sha256sum -c "$o/raw/source.sha256"
"$o/raw/native.test" -test.run '^(TestMA486RecipeIdentity|TestListObjectsV2_LexicalOrderingAndUnicode)$' -test.v -test.count=1 >"$o/raw/guarded-outputs.log" 2>&1
"$go" test -race -v -run '^(TestMA534FrontcodedPoints|TestMA538RealNamespacePoints|TestNamespaceGenerationAgainstModel|TestNamespaceConcurrentConsolidation|TestMA524PlainValueCapacity|TestRepParquetParallelReplayIsExact)$' -count=1 >"$o/raw/race.log" 2>&1
"$go" vet . >"$o/raw/vet.log" 2>&1
"$go" build -o "$o/raw/ma541-alone" zeros3.go >"$o/raw/build.log" 2>&1
(cd "$o/raw";sha256sum ma541-alone)> "$o/raw/standalone.sha256"
