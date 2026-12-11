#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
test "$(cat ma1181/run.exit)" = 0
cp "$base"/{go.mod,*.go} ma1200/src/
cp ma1179/src/ma1179_test.go ma1180/src/ma1180_test.go ma1181/src/ma1181_test.go ma1200/src/
sha256sum -c lr430/raw/archives.sha256
for v in 1181 1186 1195;do
  test "$(cat ma$v/run.exit)" = 0
  test ! -s ma$v/raw/producer-key-diff.log
  sed -E 's/^const rgProducerSource = "[a-f0-9]{64}"/const rgProducerSource = ""/' "ma$v/src/zeros3.go" >"ma1200/tmp/$v.go"
done
git merge-file -p ma1200/tmp/1186.go ma1200/tmp/1181.go ma1200/tmp/1195.go >ma1200/src/zeros3.go
cp ma1195/receipt_test.go ma1200/src/ma1195_test.go

export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1200/tmp"
gofmt -w ma1200/src/zeros3.go
cp ma1200/src/zeros3.go ma1200/tmp/before.go
(cd ma1200/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma1200/raw/stamp.log 2>&1
for f in ma1200/src/zeros3.go ma1200/tmp/before.go;do sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$f" >"${f%.go}.nostamp";done
cmp ma1200/{src/zeros3,tmp/before}.nostamp
for f in ma1200/src/zeros3.go "$base/zeros3.go";do sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' "$f" >"${f%.go}.sums";done
diff -u "$base/zeros3.sums" ma1200/src/zeros3.sums >ma1200/raw/producer-key-diff.log || [ "$?" = 1 ]
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1200/src/zeros3.go >ma1200/tier-maintenance-portfolios-df6970.patch || [ "$?" = 1 ]
mkdir -p ma1200/reconstructed
cp "$base/zeros3.go" ma1200/reconstructed/
patch --batch --fuzz=0 -p1 -d ma1200/reconstructed <ma1200/tier-maintenance-portfolios-df6970.patch >ma1200/raw/zero-fuzz.log
cmp ma1200/{src,reconstructed}/zeros3.go
sha256sum recovery-df6970/src/zeros3.go ma1200/{src,reconstructed}/zeros3.go >ma1200/raw/source-pins.txt
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1200/src/{zeros3,ma1179_test,ma1180_test,ma1181_test,ma1195_test}.go)"
cd ma1200/src
run_phase focused ../raw/focused.log go test -short -v -run '^Test(DF45ProducerIdentity|MA1179GuardedTierPlan|MA1180TierStatus|MA1181TierCopy|MA1195VerifyWorkspace|MA1195WorkspaceBoundary|Tier_LifecycleCompactMoveReads|Tier_MoveExistingTarget|Tier_MoveCrashPoints)$' -count=1 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(DF45ProducerIdentity|MA1179GuardedTierPlan|MA1180TierStatus|MA1181TierCopy|MA1195VerifyWorkspace|MA1195WorkspaceBoundary|Tier_LifecycleCompactMoveReads|Tier_MoveExistingTarget|Tier_MoveCrashPoints)$' -count=1 -timeout=240s
for lane in focused race;do for n in MA1179GuardedTierPlan MA1180TierStatus MA1181TierCopy MA1195VerifyWorkspace MA1195WorkspaceBoundary;do grep -q "^--- PASS: Test$n " "../raw/$lane.log";done;done
for arch in amd64 arm64;do
 run_phase "$arch" "../raw/build-$arch.log" bash -c 'set -e; CGO_ENABLED=0 GOOS=linux GOARCH="$1" go build -o "$2" zeros3.go; go version -m "$2"; sha256sum "$2"; rm "$2"' -- "$arch" "../tmp/zeros3-$arch"
 grep -F "GOARCH=$arch" "../raw/build-$arch.log" >/dev/null
 grep -F "GOOS=linux" "../raw/build-$arch.log" >/dev/null
done
printf '0\n' >../run.exit
