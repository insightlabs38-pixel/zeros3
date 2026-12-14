#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3128/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3128/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3128/src/;done
test ! -L ma3128/src/zeros3.go
test "$(git hash-object ma3044/upstream/zeros3.go)" = 5b26f4bbe9120694084db55cb7cb761681b8af66
test "$(cat ma3122/run.exit)" = 0
test "$(cat ma3110/run.exit)" = 0
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3128/src/$n"
done
test ! -L ma3128/src/zeros3.go
test "$(git hash-object ma3122/src/zeros3.go)" = "$(cat ma3122/raw/engine.blob)"
python3 ma3128/generate.py ma3122/src/zeros3.go ma3128/src/zeros3.go
cp ma3128/contention_test.go ma3128/src/audit_contention_test.go
gofmt -w ma3128/src/{zeros3,audit_contention_test}.go
cd ma3128/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_contention_test.go);$GOMAXPROCS"
targets='^TestMA3128PointContention$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -timeout=1000s -count=1
grep -q 'MA3128 exact signed archived lookups=4608 ordinary writes=1008' ../raw/focus.log
test "$(grep -c MA3128_PAIR ../raw/focus.log)" = 48
printf '0\n' >../run.exit
