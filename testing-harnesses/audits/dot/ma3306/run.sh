#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3306/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 ma3306/hydrate.py >ma3306/raw/root-check.log
test "$(git hash-object ma3306/upstream/zeros3.go)" = be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9
mkdir -p ma3306/{tmp,raw}
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1850000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3306/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=90 GOFLAGS="-p=1 -buildvcs=false"
cd ma3306/upstream
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../owner-root.json zeros3.go zeros3_df{99,100}_test.go);$GOMAXPROCS"
targets='^(TestDF99AuthorityBatchEquivalent|TestDF99AuthorityBatchLostReply|TestDF99LookaheadAdmission|TestDF99AuthorityPartitionMixed|TestDF100SnapshotCodecMatchesJSON|TestDF100PruneCheckpoint|TestDF100PagedPublishWriters|TestDF100RestoreCommitWitness|TestDF45ProducerIdentity)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=300s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=360s
for p in focus race;do test "$(grep -c '^--- PASS: Test' "../raw/$p.log")" = 9;done
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
