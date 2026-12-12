#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f lr739/run.exit ] || exit 0
. ./run-tools/run_phase.sh
base=recovery-df84-85-1e83878/zeros3.go
test "$(git hash-object "$base")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
(cd lr735; sha256sum -c raw/references.sha256)
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOMAXPROCS=2 PATH="$d/toolchain/go/bin:$PATH" GOFLAGS="-p=1 -buildvcs=false"
python3 lr739/generate.py "$base" lr739/tmp/stock.go
cp lr739/plan_test.go lr739/tmp/plan_test.go
export LR739_FIXTURE="$PWD/lr735/tmp/cmake-4.3.6-gzip.refs"
cd lr739
export AUDIT_INPUT_KEY="$(go version);$(sha256sum tmp/{stock.go,plan_test.go} "$LR739_FIXTURE");$GOMAXPROCS"
run_phase focus raw/focus.log go test -v -run '^TestLR739Exact$' -count=1 -timeout=65s tmp/stock.go tmp/plan_test.go
run_phase bench raw/bench.log go test -v -benchtime=85ms -run '^TestLR739Method$' -count=1 -timeout=100s tmp/stock.go tmp/plan_test.go
test "$(grep -c 'LR739 row' raw/bench.log)" = 72
printf '0\n' >run.exit
