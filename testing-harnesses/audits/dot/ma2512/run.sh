#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2512/run.exit ]||exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2512/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA2512_CORPUS="$PWD/lr735/fixture"
. ./run-tools/run_phase.sh
test "$(git hash-object ma2508/tmp/base/zeros3.go)" = 537af41e4a1f5121cfc9756e4c127202643f7f05
sha256sum -c ma2512/fixtures.sha256
python3 ma2512/generate.py ma2508/tmp/base/zeros3.go ma2512/src/zeros3.go
for f in "$PWD"/ma2508/tmp/base/{go.mod,*_test.go};do ln -sf "$f" ma2512/src/;done
cp ma2512/ma2512_test.go ma2512/src/
gofmt -w ma2512/src/ma2512_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2502/integration-root-manifest.json ma2512/src/{zeros3.go,ma2512_test.go} ma2512/fixtures.sha256);$GOMAXPROCS"
git hash-object ma2512/src/zeros3.go >ma2512/raw/engine.blob
(cd ma2512/src;run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2512OwnerHintsRelease|TestMA2512OwnerHintMutationFallsThrough|TestDF86DirSyncWindowsMatchPerFile|TestDF86DirSyncWindowsShareDeliveredChunks|TestDF86DirSyncSharedFailureFallsBack)$' -count=1 -timeout=180s)
(cd ma2512/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2512OwnerHintMutationFallsThrough|TestDF86DirSyncWindowsShareDeliveredChunks)$' -count=1 -timeout=140s)
printf '0\n' >ma2512/run.exit
