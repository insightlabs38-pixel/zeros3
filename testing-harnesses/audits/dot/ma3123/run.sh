#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3123/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3123/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3123/src/;done
test ! -L ma3123/src/zeros3.go
test "$(git hash-object ma3044/upstream/zeros3.go)" = 5b26f4bbe9120694084db55cb7cb761681b8af66
test "$(cat ma3121/run.exit)" = 0
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3123/src/$n"
done
test ! -L ma3123/src/zeros3.go
python3 ma3123/generate.py ma3121/upstream/zeros3.go ma3123/src/zeros3.go
cp ma3123/retained_test.go ma3123/src/audit_retained_test.go
gofmt -w ma3123/src/{zeros3,audit_retained_test}.go
cd ma3123/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_retained_test.go);$GOMAXPROCS"
targets='^(TestMA3123FirstPassCompactExact|TestDF28WarmVerifyExact|TestDF53PredictedTrialsExact|TestDF96OptimizeLeavesServingCache)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -timeout=1000s -count=1
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -timeout=1400s -count=1
for p in focus race;do
 grep -q 'MA3123 exact applied and reopened outcomes=6' "../raw/$p.log"
 grep -q 'MA3123 exact full option graphs=2 and no leftover roster' "../raw/$p.log"
done
printf '0\n' >../run.exit
