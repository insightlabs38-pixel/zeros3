#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; common="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2251/dense.exit ] || exit 0
test "$(cat ma2251/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$PWD/ma2251/tmp" GOTOOLCHAIN=local GOCACHE="$common/cache" PATH="$common/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
cp ma2251/ma2251_test.go ma2251/src/
gofmt -w ma2251/src/ma2251_test.go
cd ma2251/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2251_test.go);$GOMAXPROCS"
run_phase dense ../raw/dense.log go test -short -v -run '^TestMA2251DenseLevelEscalation$' -count=1 -timeout=30s
grep -q '^--- PASS: TestMA2251DenseLevelEscalation' ../raw/dense.log
printf '0\n' >../dense.exit
