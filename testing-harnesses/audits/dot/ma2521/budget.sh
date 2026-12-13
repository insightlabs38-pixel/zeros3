#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
test "$(cat ma2521/run.exit)" = 0
test "$(git hash-object ma2521/src/zeros3.go)" = d79fd1c16e3b4e511edbbc87142c29af6b09baa8
grep -q '^func TestMA2521BudgetBeforeOutput' ma2521/src/ma2521_test.go
export TMPDIR="$PWD/ma2521/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA2521_CORPUS="$PWD/lr735/fixture"
. ./run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2502/integration-root-manifest.json ma2521/src/{zeros3.go,ma2521_test.go} ma2521/fixtures.sha256);$GOMAXPROCS"
(cd ma2521/src;run_phase budget ../raw/budget.log go test -short -v -run '^TestMA2521BudgetBeforeOutput$' -count=1 -timeout=55s)
grep -q 'status=413' ma2521/raw/budget.log
