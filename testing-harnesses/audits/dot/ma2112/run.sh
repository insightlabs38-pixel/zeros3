#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2112/run.exit ] || exit 0
python3 run-tools/reclaim-generated-space.py
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2112/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df80-81-4074ce8"
test "$(git hash-object "$base/zeros3.go")" = 35aa81b3156f777d4d929b35fd3ea93998caff60
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2112/src/; done
rm -f ma2112/src/zeros3.go
cp "$base/zeros3.go" ma2112/src/
python3 ma2112/generate.py ma2112/src/zeros3.go
cp ma2112/ma2112_test.go ma2112/src/
cp lr651/src/lr651_test.go lr651/src/lr651_match_test.go ma2112/src/
gofmt -w ma2112/src/ma2112_test.go
cd ma2112/src
export LR631_CORPUS="$PWD/../../lr621/corpus" LR642_EXT4="$PWD/../tmp"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2112_test.go lr651_test.go lr651_match_test.go);$GOMAXPROCS;${MA2112_SKIP_MEASURE_4K:-0}"
run_phase probe ../raw/native.log env TMPDIR="$PWD/../tmp" GOTMPDIR="$tmp" go test -short -v -run '^TestMA2112SealedJ1Cursor$' -count=1 -timeout=160s
printf '0\n' >../run.exit
