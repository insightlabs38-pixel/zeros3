#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2588/run.exit ]||exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2588/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/ma2508/tmp/base"
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
test "$(cat ma2587/run.exit)" = 0
test "$(git hash-object ma2587/src/zeros3.go)" = "$(cat ma2587/raw/engine.blob)"
python3 ma2588/generate.py ma2587/src/zeros3.go ma2588/src/zeros3.go
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2588/src/;done
cp ma2588/ma2588_test.go ma2588/src/
gofmt -w ma2588/src/{zeros3.go,ma2588*test.go}
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2541/raw/final-root.json ma2588/src/{zeros3.go,ma2588_test.go});$GOMAXPROCS"
git hash-object ma2588/src/zeros3.go >ma2588/raw/engine.blob
(cd ma2588/src;run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2588DirectoryProspectiveAdmission|TestDF86DirSyncWindowsMatchPerFile|TestDF86DirSyncMutationFailsOnlyThatFile|TestDF86DirSyncSharedFailureFallsBackPerFile)$' -count=1 -timeout=240s)
(cd ma2588/src;run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2588DirectoryProspectiveAdmission|TestDF86DirSyncMutationFailsOnlyThatFile)$' -count=1 -timeout=150s)
printf '0\n' >ma2588/run.exit
