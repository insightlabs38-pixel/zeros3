#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2359/run.exit ] || exit 0
if [ -f run-tools/reclaim-generated-space.py ]; then python3 run-tools/reclaim-generated-space.py; fi
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2359/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df82-83-0796cc9"
test "$(git hash-object "$base/zeros3.go")" = 649a7525f33c60466fbab33a24e5dac106814c97
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2359/src/; done
rm -f ma2359/src/zeros3.go
cp "$base/zeros3.go" ma2359/src/
python3 ma2354/generate.py ma2359/src/zeros3.go
cp ma2359/ma2359_test.go ma2359/src/
gofmt -w ma2359/src/ma2359_test.go
cd ma2359/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2359_test.go);$GOMAXPROCS"
selector='^TestMA2359PersistedMetadataPlanner$'
selector+="${MA2359_SUBTEST:-}"
run_phase probe ../raw/native.log go test -short -v -run "$selector" -count=1 -timeout=320s
grep -q '^--- PASS: TestMA2359PersistedMetadataPlanner ' ../raw/native.log
printf '0\n' >../run.exit
