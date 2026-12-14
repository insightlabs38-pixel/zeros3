#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3307/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3306/run.exit)" = 0
owner=ma3306/upstream/zeros3.go
test "$(git hash-object "$owner")" = be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9
mkdir -p ma3307/{src,tmp,raw}
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1900000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3307/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3306/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3307/src/;done
python3 ma3307/generate.py "$owner" ma3307/src/zeros3.go
cp ma3307/ma3307_test.go ma3307/src/audit_snapshot_page_test.go
cd ma3307/src
gofmt -w zeros3.go audit_snapshot_page_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../run.sh zeros3.go audit_snapshot_page_test.go);$GOMAXPROCS"
targets='^(TestMA3307(BoundedExactPageCompare|PublishWritersAndPrices)|TestDF100PagedPublishWriters|TestMA3307AtomicWriterCut)$'
run_phase focus ../raw/focus.log env ZS3307_PRICE=1 go test -short -v -run "$targets" -count=1 -timeout=320s
run_phase race ../raw/race.log go test -short -race -v -run "$targets" -count=1 -timeout=370s
test "$(grep -c 'MA3307 exact' ../raw/focus.log)" = 8
test "$(grep -c 'MA3307 exact' ../raw/race.log)" = 6
test "$(grep -c 'MA3307 sample' ../raw/focus.log)" = 120
printf '0\n' >../run.exit
