#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f lr904/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3320/run.exit)" = 0
owner=ma3306/upstream/zeros3.go
test "$(git hash-object "$owner")" = be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9
mkdir -p lr904/{src,tmp,raw,testtmp}
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .75
python3 lr904/fill.py >lr904/raw/input-receipt.jsonl
test "$(wc -l <lr904/raw/input-receipt.jsonl)" = 2
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr904/testtmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=2800MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3306/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" lr904/src/;done
python3 ma3320/generate.py "$owner" lr904/src/zeros3.go lr900/skip.go
cp lr904/images_test.go lr904/src/audit_openwrt_images_test.go
export LR904_IMG="$r/lr904/tmp"
cd lr904/src
gofmt -w zeros3.go audit_openwrt_images_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../run.sh zeros3.go audit_openwrt_images_test.go ../inputs.json ../raw/input-receipt.jsonl);$GOMAXPROCS"
targets='^TestLR904SignedImageControls$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=240s
run_phase race ../raw/race.log env LR904_CHECK_ONLY=1 go test -short -race -v -run "$targets" -count=1 -timeout=280s
test "$(grep -c 'LR904 exact' "../raw/focus.log")" = 48
test "$(grep -c 'LR904 exact' "../raw/race.log")" = 16
printf '0\n' >../run.exit
