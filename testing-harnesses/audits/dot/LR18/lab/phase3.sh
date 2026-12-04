#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")";pwd);cd "$here"
go=$1 cache=$2 repo=$3
export GOCACHE="$cache" GOMAXPROCS=4 LR18_NATIVE_WIRES="$here/native-wires"
"$go" test -c -o lr18-extra.test . >raw/build-extra.log 2>&1
./lr18-extra.test -test.run='^TestLR18(StorageTradeoff|DispatchParity)$' -test.v >raw/storage-controls.log
pin=0905867a182544959692acbef8fc6bce9179aab8
mkdir native-final
git -C "$repo" archive "$pin" -- ':(glob)*' ':!testing-harnesses' ':!docs'|tar -xf - -C native-final
cp lr18_full_test.go native-final/
(
 cd native-final
 git apply --check ../ma28-base/ma28.patch;git apply ../ma28-base/ma28.patch
 git apply --check ../patches/projection-after-ma28.patch;git apply ../patches/projection-after-ma28.patch
 cmp zeros3.go ../variants-ma28
 "$go" test -v -run '^Test(LR18FullProof|Bundle_(RoundTripPreservesIdentityAndDeduplicates|ImportNeverTouchesNamespaceOrFormat)|BundleDelta_ExportImportRestoresTargetOverBase|FB11DeltaChangesOnly|FB09MixedManifestsAndBundle)$' . >../raw/final-focused.log 2>&1
 "$go" test -race -v -run '^Test(LR18FullProof|Bundle_RoundTripPreservesIdentityAndDeduplicates|FB09MixedManifestsAndBundle)$' . >../raw/final-race.log 2>&1
 "$go" build -o ../final-standalone zeros3.go
 sha256sum zeros3.go ../final-standalone >../raw/final-hashes.txt
)
cmp <(grep '^LR18WIRE ' raw/wire-baseline.log) <(grep '^LR18WIRE ' raw/final-focused.log)
