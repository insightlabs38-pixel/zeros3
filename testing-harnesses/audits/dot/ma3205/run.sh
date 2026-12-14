#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3205/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2450000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3205/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=2200MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3205/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3205/src/$n";done
test ! -L ma3205/src/zeros3.go
python3 ma3205/generate.py ma3121/upstream/zeros3.go ma3205/src/zeros3.go
python3 ma3205/build-test.py ma3204/native_test.go ma3205/src/audit_copy_root_reads_test.go
sha256sum -c lr868/archive-inputs.sha256
export MA3204_ROOT="$r"
cd ma3205/src
gofmt -w zeros3.go audit_copy_root_reads_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_copy_root_reads_test.go ../../lr868/archive-inputs.sha256);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA3205' -count=1 -timeout=380s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA3205BrokenClosureStillRefused$' -count=1 -timeout=320s
grep 'MA3205_RESULT' ../raw/focus.log >../raw/measurements.txt
test "$(wc -l <../raw/measurements.txt)" = 32
test "$(grep -c 'MA3205 exact signed copy bodies=16' ../raw/focus.log)" = 2
python3 ../../run-tools/compare-heldout-pairs.py ../raw/focus.log --tag MA3205_RESULT --counts 32 --metrics alloc,cpu_ns,elapsed_ns --proof exact --arms 1 >../raw/paired.json
printf '0\n' >../run.exit
