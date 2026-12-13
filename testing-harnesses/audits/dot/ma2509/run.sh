#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2509/run.exit ] || exit 0
. ./run-tools/run_phase.sh
base=ma2502/tmp/exact-integration.go
test "$(git hash-object "$base")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
(cd lr735; sha256sum -c raw/references.sha256)
export GOTOOLCHAIN=local GOCACHE="$d/cache" GOMAXPROCS=2 PATH="$d/toolchain/go/bin:$PATH" GOFLAGS="-p=1 -buildvcs=false"
python3 ma2509/generate.py "$base" ma2509/tmp/source.go
cp ma2509/frame_test.go ma2509/tmp/frame_test.go
export MA2509_FIXTURE="$PWD/lr735/tmp/cmake-4.3.6-gzip.refs"
cd ma2509
export AUDIT_INPUT_KEY="$(go version);$(sha256sum tmp/*.go "$MA2509_FIXTURE");$GOMAXPROCS"
run_phase focus raw/focus.log go test -v -run '^TestMA2509Exact$' -count=1 -timeout=80s tmp/source.go tmp/frame_test.go
run_phase bench raw/bench.log go test -v -benchtime=85ms -run '^TestMA2509Method$' -count=1 -timeout=120s tmp/source.go tmp/frame_test.go
test "$(grep -c 'MA2509 row' raw/bench.log)" = 48
printf '0\n' >run.exit
