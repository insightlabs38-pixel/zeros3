#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma564";top="$d/ma556";proof="$d/ma557"
test -s "$proof/raw/standalone.sha256"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local LR273_INPUTS="$d/lr254/input"
export MA550_DATA="$d/ma550/data" MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data" MA504_INPUT="$d/ma504/data" MA538_INPUTS="$d/ma541/input" MA534_INPUTS="$d/ma541/input" MA541_RACE_SCOPE=small
go="$d/toolchain/go/bin/go"
mkdir -p "$o/native"
test -s "$o/native/zeros3.go" || cp -al "$top/native/." "$o/native/"
cd "$o/native";sha256sum -c "$top/raw/source.sha256"
cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
git apply --no-index --check "$proof/code/ma557-reuse-fresh-packed-verify-scratch.patch"
git apply --no-index "$proof/code/ma557-reuse-fresh-packed-verify-scratch.patch"
sha256sum -c "$o/raw/pinned-pregen.sha256"
cp "$proof/code/ma557_maintenance_heap_linux_test.go" .
ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
sha256sum zeros3.go >"$o/raw/source.sha256"
names='^(TestDF45ProducerIdentity|TestVerify_DeepWholeObjectDigest.*|TestP3_DeepVerifyFindsCorruptionBetweenPasses|TestP3_DeepVerifyFindsCorruptionInjectedMidScan|TestMA533SignedNativeRanges|TestMA556SignedCatalogRanges|TestMA552PlainByteArrayCursorParity|TestMA554RowFramingParity|TestMA486RecipeIdentity|TestRepParquetParallelReplayIsExact|TestNamespaceCheckpointRejectsInvalidInterior)$'
"$go" test -v -run "$names" -count=1 >"$o/raw/exact.log" 2>&1
GOMAXPROCS=1 "$go" test -v -run '^TestMA557ActualWholeVerifyHeap$' -count=1 >"$o/raw/combined-verify.log" 2>&1
"$go" test -race -v -run '^(TestVerify_DeepWholeObjectDigest.*|TestP3_DeepVerifyFindsCorruptionBetweenPasses|TestMA556SignedCatalogRanges|TestMA552PlainByteArrayCursorParity|TestMA554RowFramingParity)$' -count=1 >"$o/raw/race.log" 2>&1
"$go" vet . >"$o/raw/vet.log" 2>&1
"$go" build -o "$o/raw/ma564-alone" zeros3.go >"$o/raw/build.log" 2>&1
(cd "$o/raw";sha256sum ma564-alone)> "$o/raw/standalone.sha256"
