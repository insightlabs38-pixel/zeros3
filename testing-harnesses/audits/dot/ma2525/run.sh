#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2525/run.exit ]||exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2525/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/ma2508/tmp/base"
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
python3 ma2525/generate.py "$base/zeros3.go" ma2525/src/zeros3.go ma2525/src/ma2525_stock_test.go
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2525/src/;done
cp ma2525/ma2525_test.go ma2525/src/
gofmt -w ma2525/src/ma2525*test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2502/integration-root-manifest.json ma2525/src/{zeros3.go,ma2525_test.go,ma2525_stock_test.go});$GOMAXPROCS"
git hash-object ma2525/src/zeros3.go >ma2525/raw/engine.blob
(cd ma2525/src;run_phase focus ../raw/focus.log go test -short -v -benchtime=50ms -run '^(TestMA2525ExactRegistry|TestMA2525IdleAndPressure|TestDF86ReplicationWindowsOverlap|TestDF86ReplicationWindowFailureFallsBack)$' -count=1 -timeout=120s)
(cd ma2525/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2525ExactRegistry|TestDF86ReplicationWindowsOverlap)$' -count=1 -timeout=100s)
printf '0\n' >ma2525/run.exit
