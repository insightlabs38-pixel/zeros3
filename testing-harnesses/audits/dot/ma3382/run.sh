#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3382/run.exit || exit 0
. ./run-tools/run_phase.sh
if ! test -f ma3382/upstream/zeros3.go || [[ "$(git hash-object ma3382/upstream/zeros3.go)" != 379e2843c58b26c3a97af3799f458a923bb302ab ]];then
 mkdir -p ma3382/raw
 python3 ma3382/hydrate.py | tee ma3382/raw/owner.log
fi
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75
tmp=$(mktemp -d /tmp/zeros3-build.XXXXXX);trap 'rm -rf -- "$tmp"' EXIT
mkdir -p ma3382/tmp
export TMPDIR="$r/ma3382/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=78 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
cd ma3382/upstream
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../owner-root.json zeros3.go);$GOMAXPROCS"
all='^(TestDF104(DebtCheckpoint|DebtCheckpointCuts|ScanSnapshotTables|SharedUnits)|TestDF105(ImportOneBarrier|OrderedPublication|ImportFaults|KillDuringImports|ShardDirBacklogDrains)|TestFB10PartPageReplayAndReconciliation|TestDF45ProducerIdentity)$'
race='^(TestDF104(DebtCheckpoint|ScanSnapshotTables|SharedUnits)|TestDF105(ImportOneBarrier|OrderedPublication|ImportFaults|ShardDirBacklogDrains)|TestFB10PartPageReplayAndReconciliation)$'
run_phase focus ../raw/focus.log go test -short -v -run "$all" -count=1 -timeout=260s
run_phase race ../raw/race.log go test -short -race -v -run "$race" -count=1 -timeout=360s
test "$(grep -c '^--- PASS: Test' ../raw/focus.log)" = 11
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" = 8
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
