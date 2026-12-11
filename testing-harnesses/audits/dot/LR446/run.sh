#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
cp "$base"/{go.mod,*.go} lr446/src/
cp lr446/receipt_test.go lr446/src/lr446_test.go
sha256sum -c lr430/raw/archives.sha256
shaq=ma1171/raw/archives.sha256; sha256sum -c "$shaq"
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr446/tmp"
gofmt -w lr446/src/lr446_test.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr446/src/{zeros3,lr446_test}.go)"
cd lr446/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestLR446WideRecallPricing$' -count=1 -timeout=240s
grep -q '^--- PASS: TestLR446WideRecallPricing ' ../raw/focused.log
printf '0\n' >../run.exit
