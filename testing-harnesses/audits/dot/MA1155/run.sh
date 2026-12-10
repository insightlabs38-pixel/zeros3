#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
cp "$base"/{go.mod,*.go} ma1155/src/
cp ma1155/test.go.txt ma1155/src/ma1155_test.go
python3 ma1155/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1155/tmp"
gofmt -w ma1155/src/{zeros3,ma1155_test}.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1155/src/{zeros3,ma1155_test}.go)"
cd ma1155/src
pat='^Test(MA1155LegacyPutReplayProjection|DF69JSONDecodeEquivalence)$'
run_phase focused ../raw/focused.log go test -short -v -run "$pat" -count=1 -timeout=180s
grep -q '^--- PASS: TestMA1155LegacyPutReplayProjection ' ../raw/focused.log
printf '0\n' >../run.exit
