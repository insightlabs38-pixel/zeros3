#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")";pwd);cd "$here"
go=$1 cache=$2 repo=$3
pin=0905867a182544959692acbef8fc6bce9179aab8
export GOCACHE="$cache" GOMAXPROCS=4 MA28_WIRES="$here/native-wires"
mkdir native-cumulative
git -C "$repo" archive "$pin" -- ':(glob)*' ':!testing-harnesses' ':!docs'|tar -xf - -C native-cumulative
cp ma28_test.go ma27_fixture_test.go native-cumulative/
cd native-cumulative
git -C "$repo" show 5f67ccec2b14422ea286000111cc159122d8c3a2:testing-harnesses/audits/dot/MA27/patches/selected.stack.patch >ma27.patch
git apply --check ma27.patch;git apply ma27.patch
git apply --check ../patches/selected.stack.patch;git apply ../patches/selected.stack.patch
"$go" test -v -run '^Test(MA28(ReadExact|ImportExact)|Bundle_(RoundTripPreservesIdentityAndDeduplicates|ExportIsDeterministicAndAtomic)|BundleDelta_ExportImportRestoresTargetOverBase|FB11DeltaChangesOnly|FB09MixedManifestsAndBundle)$' . >../raw/final-cumulative.log 2>&1
cmp <(grep -E '^(READ|IMPORT) ' ../raw/stock-exact.log) <(grep -E '^(READ|IMPORT) ' ../raw/final-cumulative.log)
