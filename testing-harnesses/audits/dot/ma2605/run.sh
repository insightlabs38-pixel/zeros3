#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2605/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
original=ma2601/original/zeros3.go
test "$(git hash-object "$original")" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2605/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for s in control src; do
 for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" "ma2605/$s/";done
 cp ma2605/ma2605_test.go ma2601/original/zeros3_df88_test.go "ma2605/$s/"
done
python3 ma2605/patch.py "$original" ma2605/tmp/clean.go
gofmt -w ma2605/tmp/clean.go
git hash-object ma2605/tmp/clean.go >ma2605/raw/engine.blob
python3 ma2605/instrument.py "$original" ma2605/control/zeros3.go
python3 ma2605/instrument.py ma2605/tmp/clean.go ma2605/src/zeros3.go
for s in control src; do gofmt -w "ma2605/$s/"{zeros3,ma2605_test}.go; done
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2605/{control,src}/{zeros3,ma2605_test,zeros3_df88_test}.go);$GOMAXPROCS"
export MA2605_BASE=1
(cd ma2605/control;run_phase control ../raw/control.log go test -short -v -run '^TestMA2605BodyProofClosesBeforePermitRelease$' -count=1 -timeout=130s)
unset MA2605_BASE
cd ma2605/src
run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2605BodyProofClosesBeforePermitRelease|TestDF88BodyProofsWithinBudget|TestDF88WholeWindowsEqualOnePlan|TestDF88DeepChunkCheckScratchReads)$' -count=1 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2605BodyProofClosesBeforePermitRelease|TestDF88BodyProofsWithinBudget)$' -count=1 -timeout=180s
printf '0\n' >../run.exit
