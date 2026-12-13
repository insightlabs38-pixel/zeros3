#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2598/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2594/original/zeros3.go)" = 0b4f492d5256244f055a486042683f6c25ee899b
test "$(git hash-object ma2594/original/zeros3_df88_test.go)" = 0eb59aed7765bc4b09da30550d16ff9a62d55456
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2598/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2598/src/;done
python3 ma2598/patch.py ma2594/original/zeros3.go ma2598/src/zeros3.go
cp ma2594/original/zeros3_df88_test.go ma2581/ma2581_test.go ma2587/ma2587_test.go ma2598/src/
gofmt -w ma2598/src/{zeros3,ma2581_test,ma2587_test}.go
git hash-object ma2598/src/zeros3.go >ma2598/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2598/src/{zeros3,zeros3_df88_test,ma2581_test,ma2587_test}.go);$GOMAXPROCS"
cd ma2598/src
run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2581TransferInputValidDescriptor|TestMA2587ProvisionalSourceSizeBoundsScan|TestDF88DirSyncReleasesPlansUnderSkew|TestDF88DirSyncUploadFailureAccounting|TestDF86DirSyncWindowsMatchPerFile|TestDF86DirSyncMutationFailsOnlyThatFile|TestDF86DirSyncSharedFailureFallsBackPerFile)$' -count=1 -timeout=220s
run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2581TransferInputValidDescriptor|TestMA2587ProvisionalSourceSizeBoundsScan|TestDF88DirSyncReleasesPlansUnderSkew)$' -count=1 -timeout=180s
printf '0\n' >../run.exit
