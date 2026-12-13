#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2522/run.exit ]||exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2522/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA2522_CORPUS="$PWD/lr735/fixture"
. ./run-tools/run_phase.sh
test "$(git hash-object ma2516/src/zeros3.go)" = 87f85c0ac18ac0b2347649c7fcd6267f75299175
sha256sum -c ma2522/fixtures.sha256
python3 ma2522/generate.py ma2516/src/zeros3.go ma2522/src/zeros3.go
for f in "$PWD"/ma2508/tmp/base/{go.mod,*_test.go};do ln -sf "$f" ma2522/src/;done
cp ma2522/ma2522_test.go ma2522/src/
gofmt -w ma2522/src/ma2522_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2502/integration-root-manifest.json ma2522/src/{zeros3.go,ma2522_test.go} ma2522/fixtures.sha256);$GOMAXPROCS"
git hash-object ma2522/src/zeros3.go >ma2522/raw/engine.blob
(cd ma2522/src;run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2522EquivalentDestOnly|TestDF86DirSyncWindowsMatchPerFile|TestDF86DirSyncWindowsShareDeliveredChunks|TestDF86DirSyncSharedFailureFallsBackPerFile)$' -count=1 -timeout=180s)
(cd ma2522/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2522EquivalentDestOnly|TestDF86ReplicationWindowsOverlap)$' -count=1 -timeout=140s)
printf '0\n' >ma2522/run.exit
