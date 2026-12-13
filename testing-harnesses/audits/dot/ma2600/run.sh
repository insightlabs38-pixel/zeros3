#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2600/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2601/original/zeros3.go)" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
test "$(git hash-object ma2601/original/zeros3_df88_test.go)" = 5053b11312a3025d87bb143752813f1dd94ab7ce
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2600/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2600/src/;done
python3 ma2600/patch.py ma2601/original/zeros3.go ma2600/src/zeros3.go
cp ma2601/original/zeros3_df88_test.go ma2600/ma2600_test.go ma2600/src/
gofmt -w ma2600/src/{zeros3,ma2600_test}.go
git hash-object ma2600/src/zeros3.go >ma2600/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2600/src/{zeros3,zeros3_df88_test,ma2600_test}.go);$GOMAXPROCS"
cd ma2600/src
run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2600NativeDestinationProjection|TestDF88DirSyncAmbiguousCommit|TestDF88DirSyncReleasesPlansUnderSkew|TestDF86DirSyncWindowsMatchPerFile|TestReplicateNamespace_SharedChunksAcrossObjectsAccountingExact|TestReplicateNamespace_DestinationConflictOneObjectFailsOthersSucceed)$' -count=1 -timeout=205s
run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2600NativeDestinationProjection|TestDF88DirSyncAmbiguousCommit|TestDF88DirSyncReleasesPlansUnderSkew|TestDF86DirSyncWindowsMatchPerFile|TestReplicateNamespace_SharedChunksAcrossObjectsAccountingExact|TestReplicateNamespace_DestinationConflictOneObjectFailsOthersSucceed)$' -count=1 -timeout=180s
printf '0\n' >../run.exit
