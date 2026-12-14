#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3213/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3209/run.exit)" = 0
test "$(git hash-object ma3209/src/zeros3.go)" = "$(cat ma3209/raw/engine.blob)"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2450000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3213/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=2000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3213/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3213/src/$n";done
test ! -L ma3213/src/zeros3.go
python3 ma3213/generate.py ma3209/src/zeros3.go ma3213/src/zeros3.go
python3 ma3213/build-test.py ma3191/native_test.go ma3213/payload.in ma3213/src/audit_direct_pin_proof_test.go
sha256sum -c lr874/archive-inputs.sha256
export MA3213_ROOT="$r"
cd ma3213/src
gofmt -w zeros3.go audit_direct_pin_proof_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_direct_pin_proof_test.go ../../lr874/archive-inputs.sha256);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA3213' -count=1 -timeout=380s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA3213ActualDeltaGuard$' -count=1 -timeout=320s
grep 'MA3213_RESULT' ../raw/focus.log >../raw/measurements.txt
test "$(wc -l <../raw/measurements.txt)" = 72
test "$(grep -c 'MA3213 exact signed copy readbacks=36' ../raw/focus.log)" = 2
for lane in focus race;do grep -q 'MA3213 exact delta roots full walker=' "../raw/$lane.log";done
python3 ../../run-tools/compare-heldout-pairs.py ../raw/focus.log --tag MA3213_RESULT --counts 72 --metrics alloc,cpu_ns,elapsed_ns --proof exact,pieces,signed --arms 1,2 >../raw/paired.json
printf '0\n' >../run.exit
