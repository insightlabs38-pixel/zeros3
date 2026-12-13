#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2632/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2601/original/zeros3.go)" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
test "$(git hash-object ma2601/original/zeros3_df88_test.go)" = 5053b11312a3025d87bb143752813f1dd94ab7ce
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2632/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2632/src/;done
test "$(cat ma2626/run.exit)" = 0
test "$(cat ma2630/run.exit)" = 0
python3 ma2632/patch.py ma2626/src/zeros3.go ma2632/src/zeros3.go
cp ma2601/original/zeros3_df88_test.go ma2632/ma2632_test.go ma2630/ma2630_test.go ma2625/ma2625_test.go ma2632/src/
gofmt -w ma2632/src/{zeros3,ma2632_test}.go
git hash-object ma2632/src/zeros3.go >ma2632/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2632/src/{zeros3,zeros3_df88_test,ma2632_test,ma2630_test,ma2625_test}.go);$GOMAXPROCS"
cd ma2632/src
tests='^(TestMA2632AbsentRecoveryTradeoff|TestMA2625RestoreWhileReplyIsLost|TestMA2630DeleteAfterUnacknowledgedCreate|TestDF86DirSyncWindowsMatchPerFile|TestDF88DirSyncUploadFailureAccounting)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=2 -timeout=205s
run_phase owner ../raw/owner.log go test -short -v -run '^TestDF88DirSyncAmbiguousCommit$/^(committed-reply-lost|partial-other-writer)$' -count=2 -timeout=205s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=180s
printf '0\n' >../run.exit
