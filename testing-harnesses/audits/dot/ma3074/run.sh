#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3074/run.exit || exit 0
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=1 GOFLAGS="-p=1 -buildvcs=false" GOPROXY=off GOSUMDB=off
test "$(git hash-object ma3044/upstream/zeros3.go)" = 5b26f4bbe9120694084db55cb7cb761681b8af66
{ printf 'package bench\nimport "cmp"\n'; sed -n '/^func nsCmpBS(/,/^}/p' ma3044/upstream/zeros3.go; } >ma3074/tmp/incoming.go
python3 ma3074/generate.py
cd ma3074/tmp
export AUDIT_INPUT_KEY="$(go version);$(sha256sum incoming.go match_test.go);$GOMAXPROCS"
run_phase matrix ../raw/matrix.log go test incoming.go match_test.go -run '^TestMA3074Exact$' -bench '^BenchmarkMA3074$' -benchtime=110ms -count=6 -v
grep -q 'MA3074 exact comparator pairs=132617' ../raw/matrix.log
test "$(grep -c '^BenchmarkMA3074/.*ns/op' ../raw/matrix.log)" = 180
printf '0\n' >../run.exit
