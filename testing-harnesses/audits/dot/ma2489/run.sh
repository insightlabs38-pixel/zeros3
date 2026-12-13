#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2489/run.exit ] || exit 0
. ./run-tools/run_phase.sh
base=recovery-df84-85-1e83878/zeros3.go
test "$(git hash-object "$base")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
(cd lr735; sha256sum -c raw/references.sha256)
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOMAXPROCS=2 PATH="$d/toolchain/go/bin:$PATH" GOFLAGS="-p=1 -buildvcs=false"
python3 ma2489/generate.py "$base" ma2489/tmp/source.go
cp ma2489/wire_test.go ma2489/tmp/wire_test.go
export MA2489_FIXTURE="$PWD/lr735/tmp/cmake-4.3.6-gzip.refs"
cd ma2489
export AUDIT_INPUT_KEY="$(go version);$(sha256sum tmp/*.go "$MA2489_FIXTURE");$GOMAXPROCS"
run_phase focus raw/focus.log go test -v -run '^TestMA2489Exact$' -count=1 -timeout=80s tmp/source.go tmp/wire_test.go
run_phase bench raw/bench.log go test -v -benchtime=85ms -run '^TestMA2489Method$' -count=1 -timeout=120s tmp/source.go tmp/wire_test.go
test "$(grep -c 'MA2489 row' raw/bench.log)" = 48
printf '0\n' >run.exit
