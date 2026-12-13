#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2542/run.exit ]||exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2542/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA2542_CORPUS="$PWD/lr735/fixture"
. ./run-tools/run_phase.sh
base="$PWD/ma2508/tmp/base"
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
sha256sum -c ma2542/fixtures.sha256
python3 ma2542/generate.py "$base/zeros3.go" ma2542/src/zeros3.go ma2542/src/ma2542_stock_test.go
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2542/src/;done
cp ma2542/ma2542_test.go ma2542/src/
gofmt -w ma2542/src/ma2542*test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2502/integration-root-manifest.json ma2542/src/{zeros3.go,ma2542_test.go,ma2542_stock_test.go} ma2542/fixtures.sha256);$GOMAXPROCS"
git hash-object ma2542/src/zeros3.go >ma2542/raw/engine.blob
(cd ma2542/src;run_phase focus ../raw/focus.log go test -short -v -benchtime=45ms -run '^(TestMA2542NativeNormalize|TestDF86ReplicationWindowsOverlap|TestDF86DirSyncWindowsMatchPerFile)$' -count=1 -timeout=135s)
test "$(grep -c 'MA2542 lane=' ma2542/raw/focus.log)" = 18
(cd ma2542/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestDF86ReplicationWindowsOverlap|TestDF86DirSyncWindowsMatchPerFile)$' -count=1 -timeout=110s)
printf '0\n' >ma2542/run.exit
