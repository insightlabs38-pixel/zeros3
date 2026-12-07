#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma555";top="$d/ma549";proof="$d/ma554";fit="$d/ma551"
exec 9>"$d/.small-native-compiler.lock"; flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
export MA538_INPUTS="$d/ma541/input" MA534_INPUTS="$d/ma541/input" MA541_RACE_SCOPE=small MA551_FIXTURES="$fit/frozen"
export MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data" MA504_INPUT="$d/ma504/data"
go="$d/toolchain/go/bin/go"
mkdir -p "$o/native"
test -s "$o/native/zeros3.go" || cp -al "$top/native/." "$o/native/"
cd "$o/native";sha256sum -c "$top/raw/source.sha256"
cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
git apply --no-index --check "$proof/code/ma554-proof-only-framing.patch"
git apply --no-index "$proof/code/ma554-proof-only-framing.patch"
sha256sum -c "$o/raw/pinned-pregen.sha256"
cp "$proof/code/ma554_row_framing_parity_test.go" .
cp "$fit/code/ma551_namespace_payload_cost_linux_test.go" .
ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
sha256sum zeros3.go >"$o/raw/source.sha256"
names='^(TestMA554RowFramingParity|TestDF45ProducerIdentity|TestMA486RecipeIdentity|TestMA534FrontcodedPoints|TestMA538RealNamespacePoints|TestNamespaceGenerationAgainstModel|TestNamespaceGenerationDamage|TestNamespaceGenerationHashChain|TestNamespaceCheckpointMatchesHistoryMultipartAndTail|TestNamespaceCheckpointRejectsInvalidInterior|TestListObjectsV2_LexicalOrderingAndUnicode|TestMA533SignedNativeRanges|TestMA537Layouts|TestRepParquetParallelReplayIsExact|TestMA504MultiblockExtent)$'
"$go" test -v -run "$names" -count=1 >"$o/raw/exact.log" 2>&1
GOMAXPROCS=1 "$go" test -v -run '^TestMA551NamespacePayloadCost$' -count=1 >"$o/raw/native.same-fixture.log" 2>&1
grep 'physicalSHA=' "$o/raw/native.same-fixture.log" | sed 's/^.* MA551/MA551/' >"$o/raw/tested-fixture-pages.txt"
grep 'physicalSHA=' "$proof/raw/frozen-0/native.bench.log" | head -2 | sed 's/^.* MA551/MA551/' >"$o/raw/expected-fixture-pages.txt"
cmp "$o/raw/expected-fixture-pages.txt" "$o/raw/tested-fixture-pages.txt"
"$go" test -race -v -run '^(TestMA554RowFramingParity|TestMA534FrontcodedPoints|TestMA538RealNamespacePoints|TestNamespaceGenerationDamage|TestNamespaceCheckpointRejectsInvalidInterior|TestMA537Layouts|TestRepParquetParallelReplayIsExact)$' -count=1 >"$o/raw/race.log" 2>&1
"$go" vet . >"$o/raw/vet.log" 2>&1
"$go" build -o "$o/raw/ma555-alone" zeros3.go >"$o/raw/build.log" 2>&1
(cd "$o/raw";sha256sum ma555-alone)> "$o/raw/standalone.sha256"
