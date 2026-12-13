#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
test "$(cat ma2550/run.exit)" = 0
test "$(git hash-object ma2550/src/zeros3.go)" = "$(cat ma2550/raw/engine.blob)"
export TMPDIR="$PWD/ma2550/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2502/integration-root-manifest.json ma2550/src/{zeros3.go,ma2550_test.go,ma2550_stock_test.go});$GOMAXPROCS"
(cd ma2550/src;run_phase replicates ../raw/replicates.log go test -short -v -run '^TestMA2550WholeBlocksNative$' -count=4 -timeout=120s)
test "$(grep -c 'MA2550 roots=' ma2550/raw/replicates.log)" = 12
