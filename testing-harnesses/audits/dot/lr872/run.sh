#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f lr872/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2450000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr872/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=2500MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" lr872/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "lr872/src/$n";done
test ! -L lr872/src/zeros3.go
python3 lr872/generate.py ma3121/upstream/zeros3.go lr872/src/zeros3.go
python3 lr872/build-test.py ma3191/native_test.go lr872/test-body.in lr872/src/audit_cache_priority_test.go
sha256sum -c lr871/archive-inputs.sha256
export LR872_ROOT="$r" LR872_TRACE_OUT="$r/lr872/raw/trace.json"
cd lr872/src
gofmt -w zeros3.go audit_cache_priority_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_cache_priority_test.go ../../lr871/archive-inputs.sha256);$GOMAXPROCS"
run_phase trace ../raw/trace.log go test -short -v -run '^TestLR872ActualCacheTrace$' -count=1 -timeout=260s
test "$(grep -c 'LR872 scope=' ../raw/trace.log)" = 10
test -s ../raw/trace.json
python3 ../replay.py ../raw/trace.json --budgets 32768 65536 131072 262144 >../raw/fixed-trace.json
printf '0\n' >../run.exit
