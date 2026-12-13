#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2737/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2737/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2737/src/;done
cp "$owner" ma2737/src/zeros3.go
gofmt -w ma2737/stage_cap_test.go
cp ma2737/stage_cap_test.go ma2737/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2737/src/{zeros3.go,stage_cap_test.go,zeros3_test.go,zeros3_b4_test.go,zeros3_df72_test.go});$GOMAXPROCS"
cd ma2737/src
tests='^TestMA2737BoundedStagingProgress$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=185s
printf '0\n' >../run.exit
