#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")";pwd);cd "$here"
go=$1 repo=$2 cache=$3
export GOCACHE="$cache" GOMAXPROCS=4 MA27_FIXTURES="$here/fixtures"
base=0905867a182544959692acbef8fc6bce9179aab8
ledgers=testing-harnesses/audits/dot
mkdir native-cumulative
git -C "$repo" archive "$base" -- ':(glob)*' ':!testing-harnesses' ':!docs' | tar -xf - -C native-cumulative
cp ma27_test.go ma27_review_test.go native-cumulative/
cd native-cumulative
for src in MA25 MA26;do
 git -C "$repo" show "origin/audit/dot:$ledgers/$src/patches/selected.stack.patch" >"$src.patch"
 git apply --check "$src.patch"
 git apply "$src.patch"
done
git apply --check ../patches/selected.stack.patch
git apply ../patches/selected.stack.patch
"$go" test -v -run '^Test(MA27(Wire|Cursor|LegacyCopy)|FB11DeltaChangesOnly|Bundle_(RoundTripPreservesIdentityAndDeduplicates|ExportIsDeterministicAndAtomic)|NamespaceCheckpointMatchesHistoryMultipartAndTail)$' . >../raw/final-cumulative.log 2>&1
