#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2066/run.exit ] || exit 0
python3 run-tools/reclaim-generated-space.py
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2066/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df80-81-4074ce8"
test "$(git hash-object "$base/zeros3.go")" = 35aa81b3156f777d4d929b35fd3ea93998caff60
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2066/src/; done
rm -f ma2066/src/zeros3.go
cp "$base/zeros3.go" ma2066/src/
python3 ma2066/generate.py ma2066/src/zeros3.go
cp ma2066/ma2066_test.go ma2066/src/
cp lr651/src/lr651_test.go lr651/src/lr651_match_test.go ma2066/src/
gofmt -w ma2066/src/ma2066_test.go
mkdir -p ma2066/tmp/stores
cp -an ma1958/tmp/store/{curl,nginx} ma2066/tmp/stores/
export MA2066_STORES="$PWD/ma2066/tmp/stores"
cd ma2066/src
export LR631_CORPUS="$PWD/../../lr621/corpus" LR642_EXT4="$PWD/../tmp"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2066_test.go lr651_test.go lr651_match_test.go);$GOMAXPROCS"
run_phase probe ../raw/native.log env TMPDIR="$PWD/../tmp" GOTMPDIR="$tmp" go test -short -v -run '^TestMA2066PlannerBookkeepingControls$' -count=1 -timeout=200s
test "$(grep -c 'MA2066 row' ../raw/native.log)" = 80
printf '0\n' >../run.exit
