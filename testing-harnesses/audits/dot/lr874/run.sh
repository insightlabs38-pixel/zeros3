#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f lr874/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
test "$(cat lr873/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2450000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr874/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=2500MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" lr874/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "lr874/src/$n";done
test ! -L lr874/src/zeros3.go
cp ma3121/upstream/zeros3.go lr874/src/zeros3.go
python3 lr874/build-test.py ma3191/native_test.go lr874/payload.in lr874/src/audit_cache_churn_test.go
sha256sum -c lr874/archive-inputs.sha256
export LR874_ROOT="$r"
cd lr874/src
gofmt -w audit_cache_churn_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_cache_churn_test.go ../archive-inputs.sha256);$GOMAXPROCS"
run_phase proof ../raw/proof.log go test -short -v -run '^TestLR874RealPlanCacheChurn$' -count=1 -timeout=260s
grep 'LR874 phase=' ../raw/proof.log >../raw/measurements.txt
test "$(wc -l <../raw/measurements.txt)" = 9
grep -q 'LR874 exact repeat graphs=4' ../raw/proof.log
printf '0\n' >../run.exit
