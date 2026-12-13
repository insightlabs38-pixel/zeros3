#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2477/run.exit ] || exit 0
. ./run-tools/run_phase.sh
base=recovery-df84-85-1e83878/zeros3.go
test "$(cat lr739/run.exit)" = 0
test "$(git hash-object "$base")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
(cd lr735; sha256sum -c raw/references.sha256)
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOMAXPROCS=2 PATH="$d/toolchain/go/bin:$PATH" GOFLAGS="-p=1 -buildvcs=false"
python3 lr739/generate.py "$base" ma2477/tmp/stock.go
cp lr739/plan_test.go ma2477/tmp/lr739_test.go
cp ma2477/plan_test.go ma2477/tmp/hint_test.go
export LR739_FIXTURE="$PWD/lr735/tmp/cmake-4.3.6-gzip.refs"
cd ma2477
export AUDIT_INPUT_KEY="$(go version);$(sha256sum tmp/*.go "$LR739_FIXTURE");$GOMAXPROCS"
run_phase focus raw/focus.log go test -v -run '^TestMA2477Exact$' -count=1 -timeout=70s tmp/stock.go tmp/lr739_test.go tmp/hint_test.go
run_phase bench raw/bench.log go test -v -benchtime=85ms -run '^TestMA2477PairedHints$' -count=1 -timeout=115s tmp/stock.go tmp/lr739_test.go tmp/hint_test.go
test "$(grep -c 'MA2477 row' raw/bench.log)" = 96
printf '0\n' >run.exit
