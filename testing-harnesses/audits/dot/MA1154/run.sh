#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
cp "$base"/{go.mod,*.go} ma1154/src/
cp ma1154/receipt_test.go ma1154/src/ma1154_test.go
python3 ma1154/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1154/tmp"
gofmt -w ma1154/src/{zeros3,ma1154_test}.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1154/src/{zeros3,ma1154_test}.go)"
cd ma1154/src
pat='^Test(MA1154AuthoritySignedPrefetch|DF70PrefetchCachedPieces)$'
run_phase focused ../raw/focused.log go test -short -v -run "$pat" -count=1 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run "$pat" -count=1 -timeout=215s
grep -q '^--- PASS: TestMA1154AuthoritySignedPrefetch ' ../raw/focused.log
grep -q '^--- PASS: TestMA1154AuthoritySignedPrefetch ' ../raw/race.log
printf '0\n' >../run.exit
