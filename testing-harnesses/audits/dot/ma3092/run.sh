#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3092/run.exit || exit 0
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=1 GOFLAGS="-p=1 -buildvcs=false" GOPROXY=off GOSUMDB=off
test "$(git hash-object ma3044/upstream/zeros3.go)" = 5b26f4bbe9120694084db55cb7cb761681b8af66
{ printf 'package roster\n';sed -n '/^type segRecord struct {/,/^}/p' ma3044/upstream/zeros3.go; } >ma3092/tmp/actual.go
cp ma3092/roster_test.go ma3092/tmp/
cd ma3092/tmp
export AUDIT_INPUT_KEY="$(go version);$(sha256sum actual.go roster_test.go);$GOMAXPROCS"
run_phase matrix ../raw/matrix.log go test actual.go roster_test.go -run '^TestMA3092Exact$' -bench '^BenchmarkMA3092$' -benchtime=90ms -count=5 -v
grep -q 'MA3092 exact descriptor rosters=3072' ../raw/matrix.log
test "$(grep -c '^BenchmarkMA3092/.*ns/op' ../raw/matrix.log)" = 140
printf '0\n' >../run.exit
