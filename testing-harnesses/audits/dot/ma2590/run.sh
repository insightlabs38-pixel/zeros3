#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2590/run.exit ]||exit 0
for k in ma2581 ma2585 ma2587 ma2588;do test "$(cat "$k/run.exit")" = 0;done
base="$PWD/ma2508/tmp/base"
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
test "$(git hash-object ma2588/src/zeros3.go)" = "$(cat ma2588/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2590/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2590/src/;done
cp ma2588/src/zeros3.go ma2590/src/
patch --batch --fuzz=0 -d ma2590/src -p1 <ma2581/dir-sync-live-file-descriptor.patch
patch --batch --fuzz=0 -d ma2590/src -p1 <ma2585/release-completed-dir-plans.patch
cp ma2581/ma2581_test.go ma2587/ma2587_test.go ma2588/ma2588_test.go ma2590/ma2590_test.go ma2590/src/
gofmt -w ma2590/src/{zeros3,ma2581_test,ma2587_test,ma2588_test,ma2590_test}.go
git hash-object ma2590/src/zeros3.go >ma2590/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2590/src/{zeros3,ma2581_test,ma2587_test,ma2588_test,ma2590_test}.go);$GOMAXPROCS"
cd ma2590/src
run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2590OversizeSoloTransfer|TestMA2581TransferInputValidDescriptor|TestMA2587ProvisionalSourceSizeBoundsScan|TestMA2588DirectoryProspectiveAdmission|TestDF86DirSyncWindowsMatchPerFile|TestDF86DirSyncMutationFailsOnlyThatFile|TestDF86DirSyncSharedFailureFallsBackPerFile)$' -count=1 -timeout=225s
run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2590OversizeSoloTransfer|TestMA2587ProvisionalSourceSizeBoundsScan|TestDF86DirSyncSharedFailureFallsBackPerFile)$' -count=1 -timeout=180s
printf '0\n' >../run.exit
