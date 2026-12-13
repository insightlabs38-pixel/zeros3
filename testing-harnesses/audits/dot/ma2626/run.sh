#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2626/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2601/original/zeros3.go)" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
test "$(git hash-object ma2601/original/zeros3_df88_test.go)" = 5053b11312a3025d87bb143752813f1dd94ab7ce
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2626/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2626/src/;done
test "$(cat ma2615/run.exit)" = 0
test "$(cat ma2625/run.exit)" = 0
test "$(git hash-object ma2615/src/zeros3.go)" = dc4d69117f696ce110165ea1064c5efbbedcd901
python3 ma2626/patch.py ma2615/src/zeros3.go ma2626/src/zeros3.go
cp ma2601/original/zeros3_df88_test.go ma2615/src/{ma2594_test,ma2597_test,ma2599_test}.go ma2626/ma2596_test.go ma2625/ma2625_test.go ma2626/src/
gofmt -w ma2626/src/{zeros3,ma2594_test,ma2596_test,ma2597_test,ma2599_test,ma2625_test}.go
git hash-object ma2626/src/zeros3.go >ma2626/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2626/src/{zeros3,zeros3_df88_test,ma2594_test,ma2596_test,ma2597_test,ma2599_test,ma2625_test}.go);$GOMAXPROCS"
cd ma2626/src
run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2625RestoreWhileReplyIsLost|TestMA2597MutationDuringUploadFallback|TestMA2599UploadRecoveryKeepsDestinationGeneration|TestMA2594SameETagAmbiguousDirectoryCommit|TestMA2596LegacyAmbiguousDirectoryCommit|TestMA2596DirectorySameETagDifferentMetadata|TestDF88DirSyncAmbiguousCommit|TestDF88DirSyncUploadFailureAccounting|TestDF88DirSyncReleasesPlansUnderSkew|TestDF86DirSyncWindowsMatchPerFile|TestDF86DirSyncMutationFailsOnlyThatFile)$' -count=1 -timeout=205s
run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2625RestoreWhileReplyIsLost|TestMA2597MutationDuringUploadFallback|TestMA2599UploadRecoveryKeepsDestinationGeneration|TestMA2594SameETagAmbiguousDirectoryCommit|TestMA2596LegacyAmbiguousDirectoryCommit|TestMA2596DirectorySameETagDifferentMetadata|TestDF88DirSyncAmbiguousCommit)$' -count=1 -timeout=180s
printf '0\n' >../run.exit
