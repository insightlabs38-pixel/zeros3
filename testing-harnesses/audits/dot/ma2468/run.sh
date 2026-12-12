#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2468/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2468/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df87-16a1be9"
test "$(git hash-object "$base/zeros3.go")" = d42ae0ca56927c81a366ded9c79a9429061e8f04
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2468/src/; done
rm -f ma2468/src/zeros3.go
cp "$base/zeros3.go" ma2468/src/
cp ma2468/ma2468_test.go ma2468/src/
python3 ma2468/generate.py ma2468/src/zeros3.go
gofmt -w ma2468/src/{zeros3,ma2468_test}.go
cd ma2468/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_df87_test.go ma2468_test.go);$GOMAXPROCS"
export LR631_CORPUS="$PWD/../../lr621/corpus"
(cd "$LR631_CORPUS"; sha256sum -c checks-2328.sha256)
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA2468(WindowPlan|SerialAndParallelReports|FullVerify)$' -count=1 -timeout=185s
test "$(grep -c 'MA2468 native' ../raw/focus.log)" = 72
test "$(grep -c 'MA2468 full' ../raw/focus.log)" = 24
printf '0\n' >../run.exit
