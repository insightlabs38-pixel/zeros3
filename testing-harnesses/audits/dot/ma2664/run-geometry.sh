#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
test ! -f ma2664/run.exit || exit 0
base="$r/ma2508/tmp/base"; original="$r/ma2658/src/zeros3.go"
test "$(git hash-object "$original")" = 344741835c6bc6940fc14c92275758a88a195155
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2664/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2664/src/;done
gofmt -w ma2664/geometry_test.go
cp ma2664/geometry_test.go ma2601/original/zeros3_df88_test.go ma2664/src/
python3 ma2664/generate.py "$original" ma2664/trial.go
gofmt -w ma2664/trial.go
(diff -u --label a/zeros3.go --label b/zeros3.go "$original" ma2664/trial.go || [[ $? == 1 ]]) >ma2664/prefetch-page-budget-experiment.patch
git hash-object ma2664/trial.go >ma2664/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2664/{trial.go,geometry_test.go} ma2664/src/zeros3_df88_test.go "$original");$GOMAXPROCS"
cp "$original" ma2664/src/zeros3.go
(cd ma2664/src;run_phase stock ../raw/stock.log env MA2664_ARM=stock go test -short -v -run '^TestMA2664PrefetchRetainsDemandPagesUnderBudget$' -count=2 -timeout=60s)
cp ma2664/trial.go ma2664/src/zeros3.go
cd ma2664/src
tests='^(TestMA2664PrefetchRetainsDemandPagesUnderBudget|TestDF88CloseDrainsFillInFlight|TestDF88CloseAfterShortResponses|TestDF88CloseAdmissionInProgress|TestDF88SettleAndCloseConcurrent|TestDF88WarmRestartAfterReadahead)$'
run_phase focus ../raw/focus.log env MA2664_ARM=trial go test -short -v -run "$tests" -count=2 -timeout=90s
run_phase race ../raw/race.log env MA2664_ARM=trial go test -race -short -v -run "$tests" -count=1 -timeout=110s
printf '0\n' >../run.exit
