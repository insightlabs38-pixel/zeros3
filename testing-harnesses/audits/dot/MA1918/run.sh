#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma1918/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOTMPDIR="$tmp" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df79-22ab85f"
test "$(git hash-object "$base/zeros3.go")" = 5823528b8c2670ef6a7b602fae92f91b3bad5fd9
test "$(cat ma1907/run.exit)" = 0
cp ma1907/src/zeros3.go ma1918/src/
python3 ma1918/generate.py ma1918/src/zeros3.go
cp ma1918/ma1918_test.go ma1918/src/
python3 run-tools/extract-signed-fixture.py "$base" ma1918/src/audit_fixture_test.go
gofmt -w ma1918/src/*.go
cd ma1918/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum *.go ../tmp/ssa.tar);$GOMAXPROCS"
run_phase probe ../raw/native.log env GOTMPDIR="$PWD/../tmp" MA1918_CORPUS="$PWD/../tmp/ssa.tar" go test -short -v -count=1 -run '^TestMA1918MemoStageHoldout$' -timeout=150s zeros3.go ma1918_test.go audit_fixture_test.go
test "$(grep -c 'MA1918 row' ../raw/native.log)" = 36
printf '0\n' >../run.exit
