#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2601/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2601/original/zeros3.go)" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
test "$(git hash-object ma2601/original/zeros3_df88_test.go)" = 5053b11312a3025d87bb143752813f1dd94ab7ce
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2601/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2601/src/;done
python3 ma2596/patch.py ma2601/original/zeros3.go ma2601/tmp/version.go
python3 ma2599/patch.py ma2601/tmp/version.go ma2601/src/zeros3.go
cp ma2601/original/zeros3_df88_test.go ma2594/ma2594_test.go ma2596/ma2596_test.go ma2597/ma2597_test.go ma2599/ma2599_test.go ma2601/src/
gofmt -w ma2601/src/{zeros3,ma2594_test,ma2596_test,ma2597_test,ma2599_test}.go
git hash-object ma2601/src/zeros3.go >ma2601/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2601/src/{zeros3,zeros3_df88_test,ma2594_test,ma2596_test,ma2597_test,ma2599_test}.go);$GOMAXPROCS"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2601/control/;done
for f in ma2601/src/{zeros3_df88_test,ma2594_test,ma2596_test,ma2597_test,ma2599_test}.go;do cp --remove-destination "$f" ma2601/control/;done
cp ma2601/original/zeros3.go ma2601/control/
baseline() {
 local rc=0
 (cd ma2601/control && go test -short -v -run '^(TestMA2594SameETagAmbiguousDirectoryCommit|TestMA2597MutationDuringUploadFallback|TestMA2599UploadRecoveryKeepsDestinationGeneration|TestDF88DirSyncAmbiguousCommit)$' -count=1 -timeout=120s) || rc=$?
 printf 'MA2601 upstream_exit=%d\n' "$rc"
}
run_phase upstream ma2601/raw/upstream.log baseline
test "$(grep -c 'MA2601 upstream_exit=1' ma2601/raw/upstream.log)" = 1
cd ma2601/src
run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2597MutationDuringUploadFallback|TestMA2599UploadRecoveryKeepsDestinationGeneration|TestMA2594SameETagAmbiguousDirectoryCommit|TestMA2596LegacyAmbiguousDirectoryCommit|TestMA2596DirectorySameETagDifferentMetadata|TestDF88DirSyncAmbiguousCommit|TestDF88DirSyncUploadFailureAccounting|TestDF88DirSyncReleasesPlansUnderSkew|TestDF86DirSyncWindowsMatchPerFile|TestDF86DirSyncMutationFailsOnlyThatFile)$' -count=1 -timeout=205s
run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2597MutationDuringUploadFallback|TestMA2599UploadRecoveryKeepsDestinationGeneration|TestMA2594SameETagAmbiguousDirectoryCommit|TestMA2596LegacyAmbiguousDirectoryCommit|TestMA2596DirectorySameETagDifferentMetadata|TestDF88DirSyncAmbiguousCommit)$' -count=1 -timeout=180s
printf '0\n' >../run.exit
