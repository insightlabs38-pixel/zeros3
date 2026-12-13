#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2505/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2505/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df84-85-1e83878"
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2505/src/; done
rm -f ma2505/src/zeros3.go
cp "$base/zeros3.go" ma2505/src/
python3 ma2500/generate.py ma2505/src/zeros3.go
python3 ma2499/generate.py ma2505/src/zeros3.go
cp ma2505/ma2505_test.go ma2505/src/
gofmt -w ma2505/src/{zeros3,ma2505_test}.go
cd ma2505/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_test.go ma2505_test.go);$GOMAXPROCS"
run_phase focus ../raw/native.log go test -short -v -run '^TestMA2505PageSweepMemoryAndLiveSet$' -count=1 -timeout=245s
test "$(grep -c 'MA2505 row' ../raw/native.log)" = 12
test "$(grep -c 'MA2505 retention' ../raw/native.log)" = 2
printf '0\n' >../run.exit
