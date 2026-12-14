#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3208/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3204/run.exit)" = 0
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2450000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3208/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=2200MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3208/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3208/src/$n";done
test ! -L ma3208/src/zeros3.go
python3 ma3204/generate.py ma3121/upstream/zeros3.go ma3208/src/zeros3.go
python3 ma3208/build-test.py ma3204/native_test.go ma3208/src/audit_signed_copy_inventory_test.go
sha256sum -c lr868/archive-inputs.sha256
export MA3204_ROOT="$r"
cd ma3208/src
gofmt -w zeros3.go audit_signed_copy_inventory_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_signed_copy_inventory_test.go ../../lr868/archive-inputs.sha256);$GOMAXPROCS"
run_phase proof ../raw/proof.log go test -short -v -run '^TestMA3208SignedPointCopy$' -count=1 -timeout=380s
grep 'MA3208_RESULT' ../raw/proof.log >../raw/measurements.txt
test "$(wc -l <../raw/measurements.txt)" = 72
test "$(grep -c 'MA3208 exact signed copy bodies=36' ../raw/proof.log)" = 2
python3 ../../run-tools/compare-heldout-pairs.py ../raw/proof.log --tag MA3208_RESULT --counts 72 --metrics alloc,cpu_ns,elapsed_ns --proof exact,payload --arms 1,2 >../raw/paired.json
printf '0\n' >../run.exit
