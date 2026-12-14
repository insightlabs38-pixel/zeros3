#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3200/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(git hash-object ma3195/src/zeros3.go)" = 98a29663a15c14ff411c0cce3b933b8880fb34dc
test "$(cat ma3195/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2450000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3200/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=2500MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3200/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3200/src/$n";done
test ! -L ma3200/src/zeros3.go
python3 ma3200/generate.py ma3195/src/zeros3.go ma3200/src/zeros3.go
python3 ma3200/build-test.py ma3191/native_test.go ma3197/payload.in ma3200/src/audit_packed_optimizer_test.go
sha256sum -c lr871/archive-inputs.sha256
export MA3197_ROOT="$r"
cd ma3200/src
gofmt -w zeros3.go audit_packed_optimizer_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_packed_optimizer_test.go ../../lr871/archive-inputs.sha256);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA3200SharedPresenceHints$' -count=1 -timeout=210s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA3200SharedPresenceHints$' -count=1 -timeout=280s
grep 'MA3200_RESULT' ../raw/focus.log >../raw/measurements.txt
test "$(wc -l <../raw/measurements.txt)" = 54
for lane in focus race;do grep -q 'MA3200 exact shadow graphs=54' "../raw/$lane.log";done
python3 ../../run-tools/compare-heldout-pairs.py ../raw/focus.log --tag MA3200_RESULT --counts 54 --metrics alloc,cpu_ns,elapsed_ns --proof features,shortlist,estimates,options,exact --arms 1,2 >../raw/paired.json
printf '0\n' >../run.exit
