#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2596/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2594/original/zeros3.go)" = 0b4f492d5256244f055a486042683f6c25ee899b
test "$(git hash-object ma2594/original/zeros3_df88_test.go)" = 0eb59aed7765bc4b09da30550d16ff9a62d55456
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2596/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2596/src/;done
python3 ma2596/patch.py ma2594/original/zeros3.go ma2596/src/zeros3.go
cp ma2594/original/zeros3_df88_test.go ma2594/ma2594_test.go ma2596/ma2596_test.go ma2596/src/
gofmt -w ma2596/src/{zeros3,ma2594_test,ma2596_test}.go
git hash-object ma2596/src/zeros3.go >ma2596/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2596/src/{zeros3,zeros3_df88_test,ma2594_test,ma2596_test}.go);$GOMAXPROCS"
cd ma2596/src
run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2594SameETagAmbiguousDirectoryCommit|TestMA2596LegacyAmbiguousDirectoryCommit|TestMA2596DirectorySameETagDifferentMetadata|TestDF88DirSyncAmbiguousCommit|TestDF88DirSyncUploadFailureAccounting|TestDF88DirSyncReleasesPlansUnderSkew|TestDF86DirSyncWindowsMatchPerFile|TestDF86DirSyncMutationFailsOnlyThatFile)$' -count=1 -timeout=205s
run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2594SameETagAmbiguousDirectoryCommit|TestMA2596LegacyAmbiguousDirectoryCommit|TestMA2596DirectorySameETagDifferentMetadata|TestDF88DirSyncAmbiguousCommit)$' -count=1 -timeout=180s
printf '0\n' >../run.exit
