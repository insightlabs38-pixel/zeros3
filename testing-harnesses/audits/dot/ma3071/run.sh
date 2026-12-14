#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3071/run.exit || exit 0
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=1 GOFLAGS="-p=1 -buildvcs=false" GOPROXY=off GOSUMDB=off
test "$(git hash-object ma3044/upstream/zeros3.go)" = 5b26f4bbe9120694084db55cb7cb761681b8af66
{ printf 'package bench\nimport "cmp"\n'; sed -n '/^func nsCmpBS(/,/^}/p' ma3044/upstream/zeros3.go; } >ma3071/tmp/incoming.go
cp ma3071/match_test.go ma3071/tmp/
cd ma3071/tmp
export AUDIT_INPUT_KEY="$(go version);$(sha256sum incoming.go match_test.go);$GOMAXPROCS"
run_phase matrix ../raw/matrix.log go test incoming.go match_test.go -run '^TestMA3071Exact$' -bench '^BenchmarkMA3071$' -benchtime=110ms -count=6 -v
grep -q 'MA3071 exact comparator pairs=132617' ../raw/matrix.log
test "$(grep -c '^BenchmarkMA3071/.*ns/op' ../raw/matrix.log)" = 150
printf '0\n' >../run.exit
