#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3196/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3195/run.exit)" = 0
test "$(git hash-object ma3195/src/zeros3.go)" = "$(cat ma3195/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3196/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=2900MiB GOFLAGS="-p=1 -buildvcs=false"
unset ZEROS3_DF26_FULL
cd ma3195/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_df28_test.go audit_plan_cache_inflate_test.go);$GOMAXPROCS"
targets='^TestDF28(PlanCache(Upgrade|Retention|ScopedKeeps)|SpaceGateTrimsPlanCache)$'
run_phase focus ../../ma3196/raw/focus.log go test -v -run "$targets" -count=1 -timeout=300s
run_phase race ../../ma3196/raw/race.log go test -race -v -run "$targets" -count=1 -timeout=480s
for lane in focus race;do test "$(grep -c '^--- PASS: TestDF28' "../../ma3196/raw/$lane.log")" = 4;done
printf '0\n' >../../ma3196/run.exit
