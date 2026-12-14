#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3179/run.exit || exit 0
pins=()
if [[ -n "${AUDIT_QUEUE_PINS:-}" ]];then pins=(--pins "$AUDIT_QUEUE_PINS");fi
python3 run-tools/check-stage-receipts.py "$r" "${pins[@]}" ma3175
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3100000000 --age-hours .60
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3179/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3179/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3179/src/$n";done
test ! -L ma3179/src/zeros3.go
test -L ma3179/src/zeros3_fb02_fuzz_test.go
unlink ma3179/src/zeros3_fb02_fuzz_test.go
python3 ma3171/generate.py ma3121/upstream/zeros3.go ma3179/src ma3062/src/zeros3_fb02_fuzz_test.go
cp ma3179/native_test.go ma3179/src/audit_snapshot_heap_test.go
cd ma3179/src
gofmt -w zeros3.go audit_snapshot_heap_test.go zeros3_fb02_fuzz_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_snapshot_heap_test.go zeros3_fb02_fuzz_test.go);$GOMAXPROCS"
run_phase build ../raw/build.log go test -c -o ../tmp/heap.test
test -x ../tmp/heap.test
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/heap.test);650MiB"
orders=("stock compact reference" "reference stock compact" "compact reference stock" "reference compact stock" "compact stock reference" "stock reference compact")
for round in "${!orders[@]}";do
 for label in ${orders[round]};do
  arm=0;[[ "$label" != compact ]] || arm=1
  run_phase "r$round-$label" "../raw/r$round-$label.log" env GOMEMLIMIT=650MiB MA3179_ARM="$arm" ../tmp/heap.test -test.short -test.v -test.run '^TestMA3179SignedHeap$' -test.timeout=340s
 done
done
grep -H MA3179_RESULT ../raw/r*-{stock,compact,reference}.log >../raw/measurements.txt
test "$(wc -l <../raw/measurements.txt)" = 18
for field in proof exact;do
 test "$(grep -oE "$field=[a-f0-9]+" ../raw/measurements.txt | sort -u |wc -l)" = 1
done
(cd ..;python3 summarize.py raw/measurements.txt >raw/paired.json)
printf '0\n' >../run.exit
