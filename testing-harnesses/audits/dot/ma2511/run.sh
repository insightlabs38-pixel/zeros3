#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2511/run.exit ]||exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2511/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
test "$(git hash-object ma2508/tmp/base/zeros3.go)" = 537af41e4a1f5121cfc9756e4c127202643f7f05
python3 ma2511/generate.py ma2508/tmp/base/zeros3.go ma2511/src/zeros3.go
for f in "$PWD"/ma2508/tmp/base/{go.mod,*_test.go};do ln -sf "$f" ma2511/src/;done
cp ma2511/ma2511_test.go ma2511/src/
gofmt -w ma2511/src/ma2511_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2502/integration-root-manifest.json ma2511/src/{zeros3.go,ma2511_test.go});$GOMAXPROCS"
git hash-object ma2511/src/zeros3.go >ma2511/raw/engine.blob
(cd ma2511/src;run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2511BoundedSignedReuse|TestDF86ReplicationWindowsOverlap|TestDF86ReplicationWindowFailureFallsBack|TestDF86DirSyncWindowsMatchPerFile)$' -count=1 -timeout=160s)
(cd ma2511/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestDF86ReplicationWindowsOverlap|TestDF86ReplicationWindowFailureFallsBack)$' -count=1 -timeout=130s)
printf '0\n' >ma2511/run.exit
