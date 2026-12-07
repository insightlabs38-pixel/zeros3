#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma580"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA551_FIXTURES="$d/ma551/frozen"
export MA550_DATA="$d/ma550/data" MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data" MA504_INPUT="$d/ma504/data"
go="$d/toolchain/go/bin/go"
(cd "$o/raw";sha256sum -c binaries.sha256)
cd "$o/native";sha256sum -c "$o/raw/source.sha256"
fixture=testdata/fb11/snapshot-index.hex
mkdir -p "$(dirname "$fixture")"
test -e "$fixture" || cp "$d/ma2/$fixture" "$fixture"
printf '5ac3c6849cc7d56cd26a79ea847620ff9a11f62fe0bf263d43c932c41f0b7e26  %s\n' "$fixture" | sha256sum -c -
"$o/raw/native.test" -test.run '^(TestDF45ProducerIdentity|TestDF49Graph.*|TestDF49UsageFollowsFlips|TestFB11SnapshotPageIndexGolden|TestFB11SnapshotPagesAndPortableCompatibility|TestSnapshotRestore_DeepVerifyGreenAfterRestore)$' -test.v -test.count=1 >"$o/raw/frozen-qualification.log" 2>&1

"$o/raw/native.test" -test.run '^(TestMA533SignedNativeRanges|TestMA556SignedCatalogRanges|TestMA486RecipeIdentity|TestP3_DeepVerifyFindsCorruptionBetweenPasses)$' -test.v -test.count=1 >"$o/raw/interop.log" 2>&1
"$go" test -race -v -run '^(TestDF49GraphSnapshotDelete|TestDF49GraphConcurrentWrites|TestFB11SnapshotPagesAndPortableCompatibility)$' -count=1 >"$o/raw/race.log" 2>&1
"$go" vet . >"$o/raw/vet.log" 2>&1
"$go" build -o "$o/raw/ma580-alone" zeros3.go >"$o/raw/build.log" 2>&1
(cd "$o/raw";sha256sum ma580-alone)> "$o/raw/standalone.sha256"
