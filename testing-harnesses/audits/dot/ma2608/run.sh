#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2608/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
o="$PWD/ma2601/original/zeros3.go"
test "$(git hash-object "$o")" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2608/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for s in control src; do
 for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" "ma2608/$s/";done
 cp ma2575/shared_test.go ma2601/original/zeros3_df88_test.go "ma2608/$s/"
 if [ "$s" = src ]; then cp ma2575/drain_test.go "ma2608/$s/"; fi
done
python3 ma2575/generate.py "$o" ma2608/src/zeros3.go
rm -f ma2608/control/drain_test.go
cp "$o" ma2608/control/zeros3.go
gofmt -w ma2608/src/zeros3.go
git hash-object ma2608/src/zeros3.go >ma2608/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2608/{control,src}/{zeros3,zeros3_df88_test,shared_test}.go ma2608/src/drain_test.go);$GOMAXPROCS"
baseline(){
 local rc=0
 (cd ma2608/control;go test -short -v -run '^TestMA2575SharedReaderWhileClosingOtherHandle$' -count=2 -timeout=120s) || rc=$?
 printf 'MA2608 baseline_exit=%d\n' "$rc"
}
run_phase upstream ma2608/raw/upstream.log baseline
test "$(grep -c 'baseline_exit=1' ma2608/raw/upstream.log)" = 1
test "$(grep -c 'did not preserve another handle' ma2608/raw/upstream.log)" = 2
cd ma2608/src
MA2575_ARM=fixed run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2575SharedReaderWhileClosingOtherHandle|TestMA2575RootLeaseWaitsOnlyForOwnDrain|TestDF88CloseDrainsFillInFlight|TestDF88CloseAdmissionInProgress|TestDF88CloseBoundsFailedRemote|TestDF88CloseAfterShortResponses|TestDF88SettleAndCloseConcurrent|TestDF88WarmRestartAfterReadahead)$' -count=1 -timeout=195s
MA2575_ARM=fixed run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2575SharedReaderWhileClosingOtherHandle|TestMA2575RootLeaseWaitsOnlyForOwnDrain|TestDF88CloseAdmissionInProgress|TestDF88SettleAndCloseConcurrent)$' -count=1 -timeout=175s
printf '0\n' >../run.exit
