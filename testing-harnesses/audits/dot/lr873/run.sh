#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f lr873/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
test "$(cat lr872/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2450000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr873/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=2500MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" lr873/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "lr873/src/$n";done
test ! -L lr873/src/zeros3.go
python3 lr872/generate.py ma3121/upstream/zeros3.go lr873/src/zeros3.go
python3 lr873/build-test.py ma3191/native_test.go lr873/payload.in lr873/src/audit_cache_blocks_test.go
sha256sum -c lr871/archive-inputs.sha256
export LR872_ROOT="$r" LR872_TRACE_OUT="$r/lr873/raw/trace.json"
cd lr873/src
gofmt -w zeros3.go audit_cache_blocks_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_cache_blocks_test.go ../../lr871/archive-inputs.sha256);$GOMAXPROCS"
run_phase proof ../raw/proof.log go test -short -v -run '^TestLR873RealCacheBlocks$' -count=1 -timeout=260s
grep -E 'LR873 (loose|rechecked)|LR873_COMPARE' ../raw/proof.log >../raw/measurements.txt
test "$(wc -l <../raw/measurements.txt)" = 4
printf '0\n' >../run.exit
