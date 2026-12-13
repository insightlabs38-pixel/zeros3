#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2724/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2709/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2709/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2724/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2724/src/;done
cp "$source" ma2724/src/zeros3.go
gofmt -w ma2724/estimate_vs_apply_test.go
cp ma2724/estimate_vs_apply_test.go ma2724/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2724/src/{zeros3.go,estimate_vs_apply_test.go,zeros3_test.go});$GOMAXPROCS"
cd ma2724/src
tests='^TestMA2724RepackEstimateVersusPhysical$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=145s
printf '0\n' >../run.exit
