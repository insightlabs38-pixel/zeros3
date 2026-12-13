#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2536/run.exit ]||exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2536/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA2536_CORPUS="$PWD/lr735/fixture"
. ./run-tools/run_phase.sh
test "$(git hash-object ma2527/src/zeros3.go)" = a59582f6b3b7ef0dcf1209542c705f9ea1554913
sha256sum -c ma2536/fixtures.sha256
python3 ma2536/generate.py ma2527/src/zeros3.go ma2536/src/zeros3.go
for f in "$PWD"/ma2508/tmp/base/{go.mod,*_test.go};do ln -sf "$f" ma2536/src/;done
cp ma2536/ma2536_test.go ma2536/src/
gofmt -w ma2536/src/ma2536_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2502/integration-root-manifest.json ma2536/src/{zeros3.go,ma2536_test.go} ma2536/fixtures.sha256);$GOMAXPROCS"
git hash-object ma2536/src/zeros3.go >ma2536/raw/engine.blob
(cd ma2536/src;run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2536OptInSignedRoutes|TestDF86DirSyncWindowsMatchPerFile|TestDF86DirSyncWindowsShareDeliveredChunks|TestDF86DirSyncSharedFailureFallsBackPerFile)$' -count=1 -timeout=180s)
(cd ma2536/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2536OptInSignedRoutes|TestDF86DirSyncFailuresMatchPerFile)$' -count=1 -timeout=140s)
printf '0\n' >ma2536/run.exit
