#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3263/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3259/run.exit)" = 0
test "$(cat ma3260/run.exit)" = 0
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2350000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3263/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3263/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3263/src/$n";done
test ! -L ma3263/src/zeros3.go
python3 ma3263/generate.py ma3259/upstream/zeros3.go ma3263/src/zeros3.go
python3 ma3263/test-source.py ma3259/upstream/zeros3_df98_test.go ma3263/src/zeros3_df98_test.go
cp ma3260/ma3260_test.go ma3263/src/audit_hedge_stock_test.go
cp ma3263/ma3263_test.go ma3263/src/audit_reach_upload_test.go
cd ma3263/src
gofmt -w zeros3.go audit_reach_upload_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -v -run '^(TestMA3263.*|TestMA3260SamePageHedgeFanOut)$' -count=1 -timeout=320s
run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA3263.*|TestMA3260SamePageHedgeFanOut)$' -count=1 -timeout=340s
for p in focus race;do test "$(grep -c 'MA3263 exact grouped' "../raw/$p.log")" = 2;grep -q 'MA3260 exact same-page' "../raw/$p.log";done
printf '0\n' >../run.exit
