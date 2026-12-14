#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3215/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3209/run.exit)" = 0
test "$(git hash-object ma3209/src/zeros3.go)" = "$(cat ma3209/raw/engine.blob)"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2400000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3215/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3215/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3215/src/$n";done
test ! -L ma3215/src/zeros3.go
python3 ma3215/generate.py ma3209/src/zeros3.go ma3215/src/zeros3.go
cp ma3215/ma3215_test.go ma3215/src/audit_point_threshold_test.go
cd ma3215/src
gofmt -w zeros3.go audit_point_threshold_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -v -run '^TestMA3215(FailureParity|ThresholdTrace)$' -count=1 -timeout=280s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA3215FailureParity$' -count=1 -timeout=260s
grep 'MA3215_RESULT' ../raw/focus.log >../raw/measurements.txt
python3 ../../run-tools/compare-heldout-pairs.py ../raw/focus.log --tag MA3215_RESULT --counts 180 --metrics alloc,cpu_ns,elapsed_ns --proof exact,pieces --arms 1,2 >../raw/paired.json
printf '0\n' >../run.exit
