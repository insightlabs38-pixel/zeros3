#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1200 9
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$PWD/ma1701/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
base="$PWD/recovery-df7778"; test "$(git hash-object "$base/zeros3.go")" = 4eda202b6796f965c3d532772ecff10648ae3a61
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma1701/src/; done
test "$(cat ma1694/run.exit)" = 0
cp "$base/zeros3.go" ma1701/src/
cp ma1701/*_test.go ma1701/src/
python3 ma1701/generate.py ma1701/src/zeros3.go
gofmt -w ma1701/src/zeros3.go
cp ma1701/src/zeros3.go ma1701/tmp/before.go
(cd ma1701/src;ZEROS3_PRODUCER_UPDATE=1 ../../ma1634/tmp/launcher.test -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma1701/raw/producer.log 2>&1
normalize() { sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$1"; }
cmp <(normalize ma1701/src/zeros3.go) <(normalize ma1701/tmp/before.go)
cmp <(sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' "$base/zeros3.go") <(sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' ma1701/src/zeros3.go)
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1701/src/zeros3.go >ma1701/df7778-list-and-gc-including-history.patch || test "$?" = 1
cp "$base/zeros3.go" "$tmp/zeros3.go"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma1701/df7778-list-and-gc-including-history.patch >ma1701/raw/zero-fuzz.log
cmp "$tmp/zeros3.go" ma1701/src/zeros3.go
test "$(cat ma1697/run.exit)" = 0
diff -u --label a/zeros3.go --label b/zeros3.go ma1697/src/zeros3.go ma1701/src/zeros3.go >ma1701/ma1697-add-history-blocks.patch || test "$?" = 1
cp ma1697/src/zeros3.go "$tmp/zeros3.go"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma1701/ma1697-add-history-blocks.patch >ma1701/raw/zero-fuzz-incremental.log
cmp "$tmp/zeros3.go" ma1701/src/zeros3.go
cd ma1701/src
sel='^Test(MA1667PlainFirstPageCapacity|MA1674PrivateListRecordScratch|MA1681PrivateCompressedListScratch|MA1685GCDryApplyContinuity|MA1688SortedDryMetadataWalk|MA1693ReachabilityVerdictsOwnVerifiedBytes|MA1697CurrentBaseOverlayProjection|MA1701HistoryBlocksKeepOrderedExactTail|DF45ProducerIdentity|DF68ListObjectsV2MatchesIncumbent|DF68ListObjectsV2ManifestError|DF77SuffixMatchesReplay|DF48MemoMarkMatchesFullScan|P3_ReachabilityMatchesReference_Healthy|Reachability_CoversAllThreeRootCategories|P1B_MediumPack_DeadPacksCollectedByGC|GC_DryRunDeletesNothing|SnapshotGC_PinsContentWithNoOtherRoot)$'
go test -short -v -run "$sel" -count=1 -timeout=150s >../raw/focused.log 2>&1
test "$(grep -c '^--- PASS: Test' ../raw/focused.log)" = 18
go test -race -short -v -run "${sel/|DF45ProducerIdentity/}" -count=1 -timeout=150s >../raw/race.log 2>&1
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" = 17
for a in amd64 arm64;do
 CGO_ENABLED=0 GOOS=linux GOARCH="$a" go build -o "../tmp/zeros3-$a" zeros3.go
 go version -m "../tmp/zeros3-$a" >"../raw/build-$a.log"
 sha256sum "../tmp/zeros3-$a" >>"../raw/build-$a.log"
 rm "../tmp/zeros3-$a"
done
printf '0\n' >../run.exit
