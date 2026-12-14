#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3320/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3306/run.exit)" = 0
owner=ma3306/upstream/zeros3.go
test "$(git hash-object "$owner")" = be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9
mkdir -p ma3320/{src,tmp,raw}
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1900000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3320/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3306/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3320/src/;done
python3 ma3320/generate.py "$owner" ma3320/src/zeros3.go lr900/skip.go
cp ma3320/ma3320_test.go ma3320/src/audit_signed_current_ingest_test.go
test "$(cat lr902/run.exit)" = 0
python3 lr902/geometry.py >ma3320/raw/image-inputs.jsonl
python3 lr898/fixture.py lr737/fixture/curl-8.24.0.tar.gz ma3320/tmp/curl.raw >ma3320/raw/curl-input.txt
export MA3320_IMG="$r/lr902/tmp" MA3320_CURL="$r/ma3320/tmp/curl.raw"
cd ma3320/src
gofmt -w zeros3.go audit_signed_current_ingest_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../run.sh zeros3.go audit_signed_current_ingest_test.go);$GOMAXPROCS"
targets='^TestMA3320SignedCurrentIngest$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=210s
run_phase race ../raw/race.log env MA3320_CHECK_ONLY=1 go test -short -race -v -run "$targets" -count=1 -timeout=250s
test "$(grep -c 'MA3320 exact' ../raw/focus.log)" = 48
test "$(grep -c 'MA3320 exact' ../raw/race.log)" = 16
printf '0\n' >../run.exit
