#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f lr902/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3306/run.exit)" = 0
test "$(cat lr901/run.exit)" = 0
owner=ma3306/upstream/zeros3.go
test "$(git hash-object "$owner")" = be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9
mkdir -p lr902/{src,tmp,raw}
export LR902_IMG="$r/lr902/tmp" GO111MODULE=off GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=1 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
python3 lr902/geometry.py >lr902/raw/verified-geometry.jsonl
python3 lr900/extract.py "$owner" lr902/src/reference.go
cp lr900/{skip.go,cdc_test.go} lr902/src/
cp lr901/adaptive.go lr902/src/
cp lr902/images_test.go lr902/src/
cd lr902/src
gofmt -w ./*.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ./*.go ../inputs.json ../tmp/*.img);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -v -run '^TestLR902ImagesExact$' -count=1 -timeout=120s
run_phase race ../raw/race.log go test -race -v -run '^TestLR902ImagesExact$' -count=1 -timeout=160s
run_phase bench ../raw/bench.log go test -run '^$' -bench '^BenchmarkLR902WholeImage$' -benchtime=85ms -count=3 -timeout=180s
for p in focus race;do test "$(grep -c 'LR902 exact image=' "../raw/$p.log")" = 3;done
test "$(grep -c '^BenchmarkLR902WholeImage/' ../raw/bench.log)" = 108
printf '0
' >../run.exit
