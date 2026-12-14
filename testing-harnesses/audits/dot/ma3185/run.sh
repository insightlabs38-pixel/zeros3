#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3185/run.exit || exit 0
pins=()
if [[ -n "${AUDIT_QUEUE_PINS:-}" ]];then pins=(--pins "$AUDIT_QUEUE_PINS");fi
python3 run-tools/check-stage-receipts.py "$r" "${pins[@]}" ma3184
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3100000000 --age-hours .60
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3185/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3185/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3185/src/$n";done
test ! -L ma3185/src/zeros3.go
python3 ma3185/generate.py ma3121/upstream/zeros3.go ma2503/df84-85-snapshot-stream-identity.patch ma3185/src/zeros3.go
cp ma3185/native_test.go ma3185/src/audit_snapshot_heap_test.go
sha256sum -c lr868/archive-inputs.sha256
export MA3185_ROOT="$r"
cd ma3185/src
gofmt -w zeros3.go audit_snapshot_heap_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_snapshot_heap_test.go ../../lr868/archive-inputs.sha256);$GOMAXPROCS"
run_phase build ../raw/build.log go test -c -o ../tmp/heap.test
test -x ../tmp/heap.test
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/heap.test);650MiB"
orders=("stock hash prealloc both" "hash prealloc both stock" "prealloc both stock hash" "both stock hash prealloc")
for round in "${!orders[@]}";do
 for label in ${orders[round]};do
  arm=0
  if [[ "$label" == hash ]];then arm=1;fi
  if [[ "$label" == prealloc ]];then arm=2;fi
  if [[ "$label" == both ]];then arm=3;fi
  run_phase "r$round-$label" "../raw/r$round-$label.log" env GOMEMLIMIT=650MiB MA3185_ARM="$arm" ../tmp/heap.test -test.short -test.v -test.run '^TestMA3185PagedSessionOpen$' -test.timeout=340s
 done
done
grep -H MA3185_RESULT ../raw/r*-{stock,hash,prealloc,both}.log >../raw/measurements.txt
test "$(wc -l <../raw/measurements.txt)" = 16
for field in proof exact;do
 test "$(grep -oE "$field=[a-f0-9]+" ../raw/measurements.txt | sort -u |wc -l)" = 1
done
printf '0\n' >../run.exit
