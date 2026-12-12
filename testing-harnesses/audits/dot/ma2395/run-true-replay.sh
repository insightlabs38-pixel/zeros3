#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
test "$(cat ma2395/run.exit)" = 0
[ ! -f ma2395/true-replay.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2395/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
test "$(git hash-object ma2395/src/zeros3.go)" = 2e3ec45d1d2ed562defc12f5daab1e32f44a2117
grep -q '^--- PASS: TestMA2395QuietPriceUnrelatedMarks ' ma2395/raw/native.log
cp ma2395/ma2395_test.go ma2395/src/
gofmt -w ma2395/src/ma2395_test.go
cd ma2395/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2395_test.go ma2390_test.go);$GOMAXPROCS"
run_phase true-liveness ../raw/true-liveness.log go test -short -v -run '^TestMA2395QuietPriceTrueLiveness$' -count=1 -timeout=60s
grep -q '^--- PASS: TestMA2395QuietPriceTrueLiveness ' ../raw/true-liveness.log
printf '0\n' >../true-replay.exit
