#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
test "$(cat ma1178/run.exit)" = 0
cp "$base"/{go.mod,*.go} ma1181/src/
cp ma1181/receipt_test.go ma1181/src/ma1181_test.go
python3 ma1181/generate.py

export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1181/tmp"
gofmt -w ma1181/src/{zeros3,ma1181_test}.go
cp ma1181/src/zeros3.go ma1181/tmp/before.go
(cd ma1181/src;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma1181/raw/stamp.log 2>&1
for f in ma1181/src/zeros3.go ma1181/tmp/before.go;do sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$f" >"${f%.go}.nostamp";done
cmp ma1181/{src/zeros3,tmp/before}.nostamp
for f in ma1181/src/zeros3.go "$base/zeros3.go";do sed -n '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/p' "$f" >"${f%.go}.sums";done
diff -u "$base/zeros3.sums" ma1181/src/zeros3.sums >ma1181/raw/producer-key-diff.log || [ "$?" = 1 ]
diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma1181/src/zeros3.go >ma1181/tier-copy-scratch-df6970.patch || [ "$?" = 1 ]
mkdir -p ma1181/reconstructed
cp "$base/zeros3.go" ma1181/reconstructed/
patch --batch --fuzz=0 -p1 -d ma1181/reconstructed <ma1181/tier-copy-scratch-df6970.patch >ma1181/raw/zero-fuzz.log
cmp ma1181/{src,reconstructed}/zeros3.go
sha256sum recovery-df6970/src/zeros3.go ma1181/{src,reconstructed}/zeros3.go >ma1181/raw/source-pins.txt
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1181/src/{zeros3,ma1181_test}.go)"
cd ma1181/src
run_phase focused ../raw/focused.log go test -short -v -run '^Test(DF45ProducerIdentity|MA1181TierCopy|Tier_LifecycleCompactMoveReads|Tier_MoveExistingTarget|Tier_MoveCrashPoints)$' -count=1 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(DF45ProducerIdentity|MA1181TierCopy|Tier_LifecycleCompactMoveReads|Tier_MoveExistingTarget|Tier_MoveCrashPoints)$' -count=1 -timeout=240s
grep -q '^--- PASS: TestMA1181TierCopy ' ../raw/focused.log
grep -q '^--- PASS: TestMA1181TierCopy ' ../raw/race.log
printf '0\n' >../run.exit
