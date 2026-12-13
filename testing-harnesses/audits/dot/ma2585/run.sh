#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2585/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2585/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2585/src/;done
python3 ma2585/generate.py "$base/zeros3.go" ma2585/tmp/clean.go ma2585/src/zeros3.go ma2585/src/ma2585_dispatch_test.go
cp ma2585/ma2585_test.go ma2585/src/
gofmt -w ma2585/tmp/clean.go ma2585/src/{zeros3.go,ma2585_dispatch_test.go,ma2585_test.go}
git hash-object ma2585/tmp/clean.go ma2585/src/zeros3.go >ma2585/raw/input.blobs
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2585/src/{zeros3.go,ma2585_dispatch_test.go,ma2585_test.go});$GOMAXPROCS"
cd ma2585/src
run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2585CompletedWindowPlanLifetime|TestDF86DirSyncMutationFailsOnlyThatFile|TestDF86DirSyncSharedFailureFallsBackPerFile)$' -count=1 -timeout=210s
run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2585CompletedWindowPlanLifetime|TestDF86DirSyncSharedFailureFallsBackPerFile)$' -count=1 -timeout=180s
printf '0\n' >../run.exit
