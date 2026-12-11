#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
test "$(cat ma1177/run.exit)" = 0
cp "$base"/{go.mod,*.go} ma1180/src/
cp ma1180/receipt_test.go ma1180/src/ma1180_test.go
sha256sum -c lr430/raw/archives.sha256
python3 ma1180/generate.py

export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1180/tmp"
gofmt -w ma1180/src/{zeros3,ma1180_test}.go
cp ma1180/src/zeros3.go ma1180/tmp/before.go
(cd ma1180/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma1180/raw/stamp.log 2>&1
for f in ma1180/src/zeros3.go ma1180/tmp/before.go;do sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$f" >"${f%.go}.nostamp";done
cmp ma1180/{src/zeros3,tmp/before}.nostamp
for f in ma1180/src/zeros3.go "$base/zeros3.go";do sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' "$f" >"${f%.go}.sums";done
diff -u "$base/zeros3.sums" ma1180/src/zeros3.sums >ma1180/raw/producer-key-diff.log || [ "$?" = 1 ]
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1180/src/zeros3.go >ma1180/tier-status-binary-df6970.patch || [ "$?" = 1 ]
mkdir -p ma1180/reconstructed
cp "$base/zeros3.go" ma1180/reconstructed/
patch --batch --fuzz=0 -p1 -d ma1180/reconstructed <ma1180/tier-status-binary-df6970.patch >ma1180/raw/zero-fuzz.log
cmp ma1180/{src,reconstructed}/zeros3.go
sha256sum recovery-df6970/src/zeros3.go ma1180/{src,reconstructed}/zeros3.go >ma1180/raw/source-pins.txt
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1180/src/{zeros3,ma1180_test}.go)"
cd ma1180/src
run_phase focused ../raw/focused.log go test -short -v -run '^Test(DF45ProducerIdentity|MA1180TierStatus|Tier_LifecycleCompactMoveReads|Tier_MoveExistingTarget)$' -count=1 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(DF45ProducerIdentity|MA1180TierStatus|Tier_LifecycleCompactMoveReads|Tier_MoveExistingTarget)$' -count=1 -timeout=240s
grep -q '^--- PASS: TestMA1180TierStatus ' ../raw/focused.log
grep -q '^--- PASS: TestMA1180TierStatus ' ../raw/race.log
printf '0\n' >../run.exit
