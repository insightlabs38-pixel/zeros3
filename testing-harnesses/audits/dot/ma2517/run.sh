#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2517/run.exit ]||exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2517/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA2517_CORPUS="$PWD/lr735/fixture"
. ./run-tools/run_phase.sh
test "$(git hash-object ma2510/src/zeros3.go)" = fd703424bb90b740a0d44b75da40b7fbad931b24
sha256sum -c ma2517/fixtures.sha256
python3 ma2517/generate.py ma2510/src/zeros3.go ma2517/src/zeros3.go
for f in "$PWD"/ma2508/tmp/base/{go.mod,*_test.go};do ln -sf "$f" ma2517/src/;done
cp ma2517/ma2517_test.go ma2517/src/
gofmt -w ma2517/src/ma2517_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2502/integration-root-manifest.json ma2517/src/{zeros3.go,ma2517_test.go} ma2517/fixtures.sha256);$GOMAXPROCS"
git hash-object ma2517/src/zeros3.go >ma2517/raw/engine.blob
(cd ma2517/src;run_phase focus ../raw/focus.log go test -short -v -benchtime=45ms -run '^(TestMA2517FusedScanExact|TestDF86DirSyncWindowsMatchPerFile|TestDF86DirSyncWindowsShareDeliveredChunks|TestDF86DirSyncSharedFailureFallsBack)$' -count=1 -timeout=180s)
(cd ma2517/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestDF86DirSyncMutationFailsOnlyThatFile|TestDF86DirSyncWindowsShareDeliveredChunks)$' -count=1 -timeout=140s)
printf '0\n' >ma2517/run.exit
