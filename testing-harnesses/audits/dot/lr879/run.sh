#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f lr879/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat lr878/run.exit)" = 0
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2450000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr879/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=1700MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" lr879/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "lr879/src/$n";done
test ! -L lr879/src/zeros3.go
cp ma3121/upstream/zeros3.go lr879/src/zeros3.go
python3 lr879/generate-test.py lr878/native_test.go lr873/payload.in lr879/src/audit_plan_cache_gate_test.go
export LR878_ROOT="$r" LR872_TRACE_OUT="$r/lr879/raw/unused"
cd lr879/src
gofmt -w audit_plan_cache_gate_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_plan_cache_gate_test.go ../../ma3148/raw/manifest.tsv ../../ma3178/raw/manifest.tsv);$GOMAXPROCS"
run_phase proof ../raw/proof.log go test -short -v -run '^TestLR879PhysicalLongCacheGate$' -count=1 -timeout=320s
grep -E 'LR879 family|LR873 rechecked' ../raw/proof.log >../raw/measurements.txt
test "$(wc -l <../raw/measurements.txt)" = 3
grep -q 'family=vue selected=true count=734' ../raw/measurements.txt
grep -q 'family=three selected=false' ../raw/measurements.txt
printf '0\n' >../run.exit
