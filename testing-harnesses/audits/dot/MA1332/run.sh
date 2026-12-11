#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
a="$(df -B1 . | awk 'NR==2{print $4}')"; if [ "$a" -lt 1450000000 ];then python3 maintenance-0044/cache_trim.py "$d/cache";fi
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
base="$PWD/recovery-df7172/src"
test "$(git hash-object "$base/zeros3.go")" = 6eacd949501922ae8a80a1a84cfdabaf6434440a
cp "$base"/{go.mod,*.go} ma1332/src/
test "$(cat ma1330/run.exit)" = 0
python3 ma1332/generate.py

export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1332/tmp"
gofmt -w ma1332/src/{zeros3,ma1332_test}.go
cp ma1332/src/zeros3.go ma1332/tmp/before.go
(cd ma1332/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma1332/raw/stamp.log 2>&1
for f in ma1332/src/zeros3.go ma1332/tmp/before.go;do sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$f" >"${f%.go}.nostamp";done
cmp ma1332/{src/zeros3,tmp/before}.nostamp
for f in ma1332/src/zeros3.go "$base/zeros3.go";do sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' "$f" >"${f%.go}.sums";done
diff -u "$base/zeros3.sums" ma1332/src/zeros3.sums >ma1332/raw/producer-key-diff.log || [ "$?" = 1 ]
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1332/src/zeros3.go >ma1332/combined-prune-decode-df7172.patch || [ "$?" = 1 ]
mkdir -p ma1332/reconstructed
cp "$base/zeros3.go" ma1332/reconstructed/
patch --batch --fuzz=0 -p1 -d ma1332/reconstructed <ma1332/combined-prune-decode-df7172.patch >ma1332/raw/zero-fuzz.log
cmp ma1332/{src,reconstructed}/zeros3.go
sha256sum recovery-df7172/src/zeros3.go ma1332/{src,reconstructed}/zeros3.go >ma1332/raw/source-pins.txt
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1332/src/{zeros3,ma1332_test}.go)"
cd ma1332/src
selection='^Test(DF45ProducerIdentity|MA1332IntegratedRestore|MA1332IntegratedFrameEquivalence|DF48MemoForgetsPrunedVersions|DF71(NewStoreWritesCompact|MixedGenerations)|DF72(DefaultPassCompressesRawPacks|IncompressibleSampledOnce)|Prune_(ApplyBatchedFramesMatchReplay|SnapshotSurvivesPruneThenGC|SharedAndRestoredRootsStayPinned|CrashBoundaries)|Crash_JournalReplay_HistoryRecordTypesDeterministic)$'
run_phase focused ../raw/focused.log go test -short -v -run "$selection" -count=1 -timeout=210s
run_phase race ../raw/race.log go test -race -short -v -run "$selection" -count=1 -timeout=270s
for lane in focused race;do for n in DF71NewStoreWritesCompact DF72DefaultPassCompressesRawPacks MA1332IntegratedRestore MA1332IntegratedFrameEquivalence DF48MemoForgetsPrunedVersions Prune_ApplyBatchedFramesMatchReplay Prune_SharedAndRestoredRootsStayPinned DF45ProducerIdentity;do grep -q "^--- PASS: Test$n " "../raw/$lane.log";done;done
for arch in amd64 arm64;do
 run_phase "$arch" "../raw/build-$arch.log" bash -c 'set -e; CGO_ENABLED=0 GOOS=linux GOARCH="$1" go build -o "$2" zeros3.go; go version -m "$2"; sha256sum "$2"; rm "$2"' -- "$arch" "../tmp/zeros3-$arch"
 grep -F "GOARCH=$arch" "../raw/build-$arch.log" >/dev/null
 grep -F "GOOS=linux" "../raw/build-$arch.log" >/dev/null
done
printf '0\n' >../run.exit
