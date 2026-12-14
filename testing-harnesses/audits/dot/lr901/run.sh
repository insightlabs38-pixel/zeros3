#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f lr901/run.exit || exit 0
. ./run-tools/run_phase.sh
owner=ma3259/upstream/zeros3.go
test "$(git hash-object "$owner")" = aa73397937384e88f2646b2417ef8ce3327ffb0d
mkdir -p lr901/{src,tmp,raw}
export GO111MODULE=off GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=1 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
export LR900_curl="$r/lr901/tmp/curl.tar-prefix" LR900_compiler="$d/toolchain/go/bin/go" LR900_sqlite="$r/lr901/tmp/alternating.sqlite" LR901_chinook="$r/lr901/tmp/chinook.sqlite"
python3 lr898/fixture.py lr737/fixture/curl-8.24.0.tar.gz "$LR900_curl" >lr901/raw/fixtures.txt
python3 lr901/fixture.py >>lr901/raw/fixtures.txt
sha256sum "$LR900_compiler" | cut -d' ' -f1 >>lr901/raw/fixtures.txt
python3 lr900/extract.py "$owner" lr901/src/reference.go
cp lr900/{skip.go,cdc_test.go} lr901/src/
cp lr901/{adaptive.go,holdout_test.go} lr901/src/
cd lr901/src
gofmt -w ./*.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ./*.go "$LR900_curl" "$LR900_compiler" "$LR900_sqlite" "$LR901_chinook");$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -v -run '^TestLR901StreamingExact$' -count=1 -timeout=120s
run_phase race ../raw/race.log go test -race -v -run '^TestLR901StreamingExact$' -count=1 -timeout=150s
run_phase bench ../raw/bench.log go test -run '^$' -bench '^BenchmarkLR901$' -benchtime=75ms -count=3 -timeout=170s
for p in focus race;do test "$(grep -c 'LR901 exact corpus=' "../raw/$p.log")" = 9;done
test "$(grep -c '^BenchmarkLR901/' ../raw/bench.log)" = 324
printf '0\n' >../run.exit
