#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 2100 9
a="$(df -B1 . | awk 'NR==2{print $4}')"; if [ "$a" -lt 1450000000 ];then python3 maintenance-0044/cache_trim.py "$d/cache";fi
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
base="$PWD/recovery-df7172/src"
test "$(git hash-object "$base/zeros3.go")" = 6eacd949501922ae8a80a1a84cfdabaf6434440a
cp "$base"/{go.mod,*.go} ma1419/src/
test "$(cat ma1416/run.exit)" = 0
python3 ma1419/generate.py

export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1419/tmp"
gofmt -w ma1419/src/{zeros3,ma1419_seal_tail_test}.go
cp ma1419/src/zeros3.go ma1419/tmp/before.go
(cd ma1419/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma1419/raw/stamp.log 2>&1
for f in ma1419/src/zeros3.go ma1419/tmp/before.go;do sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$f" >"${f%.go}.nostamp";done
cmp ma1419/{src/zeros3,tmp/before}.nostamp
for f in ma1419/src/zeros3.go "$base/zeros3.go";do sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' "$f" >"${f%.go}.sums";done
diff -u "$base/zeros3.sums" ma1419/src/zeros3.sums >ma1419/raw/producer-key-diff.log || [ "$?" = 1 ]
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1419/src/zeros3.go >ma1419/segment-footer-capacity-df7172.patch || [ "$?" = 1 ]
mkdir -p ma1419/reconstructed
cp "$base/zeros3.go" ma1419/reconstructed/
patch --batch --fuzz=0 -p1 -d ma1419/reconstructed <ma1419/segment-footer-capacity-df7172.patch >ma1419/raw/zero-fuzz.log
cmp ma1419/{src,reconstructed}/zeros3.go
sha256sum recovery-df7172/src/zeros3.go ma1419/{src,reconstructed}/zeros3.go >ma1419/raw/source-pins.txt
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1419/src/{zeros3,ma1419_seal_tail_test}.go)"
cd ma1419/src
selection='^Test(DF45ProducerIdentity|MA1419SealTailExact|B5BlockedRoundTrip|B5DamagedStagedPackRefused|B5DictionaryCopy|P3_RepackPipelineWritesIdenticalPacks|DF55AbandonedPackStagingRemovedAtOpen|E2E_FullLifecycle|ListObjectsV2_(Empty|LexicalOrderingAndUnicode|XMLEscaping|EncodingTypeURL|PrefixDelimiterCommonPrefixes|MaxKeysOnePagination|PaginationNoDuplicateOrSkipWithDelimiter)|DF35SmallContextStoreLifecycle|DF44PackCompressorPreparedContext|DF71NewStoreWritesCompact|DF67SealProvesDurableBody|DF67AdoptedSegmentSeals|DF55OfflineSealFailureFails|P1C_(ReadersNeverSeeMissingOffsetsAcrossSeal|RecoveryCutsTornTailsAndKeepsAcknowledgedRecords|RolloverSealsIntoVerifiablePacks|BatchFailureLeavesAcknowledgedDataAndNoPartialState)|P3_SharedOpenerFindsSegmentDuringSeal)$'
run_phase focused ../raw/focused.log go test -short -v -run "$selection" -count=1 -timeout=250s
run_phase race ../raw/race.log go test -race -short -v -run "$selection" -count=1 -timeout=300s
for lane in focused race;do for n in MA1419SealTailExact P3_RepackPipelineWritesIdenticalPacks DF45ProducerIdentity DF55AbandonedPackStagingRemovedAtOpen DF67SealProvesDurableBody DF67AdoptedSegmentSeals DF55OfflineSealFailureFails P1C_RecoveryCutsTornTailsAndKeepsAcknowledgedRecords;do grep -q "^--- PASS: Test$n " "../raw/$lane.log";done;done
crash='^TestP3_RepackCrashPointsWithPipelinedStaging$/^workers=4$/^(inside_the_second_window|before_fsync)$'
run_phase crash ../raw/crash.log go test -short -v -run "$crash" -count=1 -timeout=200s
run_phase crash-race ../raw/crash-race.log go test -race -short -v -run "$crash" -count=1 -timeout=240s
for lane in crash crash-race;do
 grep -q 'PASS: TestP3_RepackCrashPointsWithPipelinedStaging/workers=4/inside_the_second_window' "../raw/$lane.log"
 grep -q 'PASS: TestP3_RepackCrashPointsWithPipelinedStaging/workers=4/before_fsync' "../raw/$lane.log"
done
for arch in amd64 arm64;do
 run_phase "$arch" "../raw/build-$arch.log" bash -c 'set -e; CGO_ENABLED=0 GOOS=linux GOARCH="$1" go build -o "$2" zeros3.go; go version -m "$2"; sha256sum "$2"; rm "$2"' -- "$arch" "../tmp/zeros3-$arch"
 grep -F "GOARCH=$arch" "../raw/build-$arch.log" >/dev/null
 grep -F "GOOS=linux" "../raw/build-$arch.log" >/dev/null
done
printf '0\n' >../run.exit
