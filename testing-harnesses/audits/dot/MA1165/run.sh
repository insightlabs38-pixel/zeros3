#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
test "$(cat ma1158/run.exit)" = 0
test "$(cat lr435/run.exit)" = 0
cp "$base"/{go.mod,*.go} ma1165/src/
python3 ma1165/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1165/tmp"
gofmt -w ma1165/src/zeros3.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1165/src/zeros3.go)"
cd ma1165/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestDF70PrefetchCachedPieces$' -count=16 -timeout=200s
run_phase race ../raw/race.log go test -race -short -v -run '^TestDF70PrefetchCachedPieces$' -count=8 -timeout=225s
test "$(grep -c '^--- PASS: TestDF70PrefetchCachedPieces ' ../raw/focused.log)" = 16
test "$(grep -c '^--- PASS: TestDF70PrefetchCachedPieces ' ../raw/race.log)" = 8
printf '0\n' >../run.exit
