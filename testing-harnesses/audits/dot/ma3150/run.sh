#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3150/run.exit || exit 0
test "$(cat ma3121/run.exit)" = 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2800000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3150/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576
owner="$r/ma3121/upstream/zeros3.go"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3150/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3150/src/$n"
done
cp ma3150/native_test.go ma3150/src/audit_scrub_order_test.go
test ! -L ma3150/src/zeros3.go
python3 ma3150/clean.py "$owner" ma3150/src/zeros3.go ma3150/src/audit_scrub_stock_test.go
gofmt -w ma3150/src/zeros3.go
git hash-object ma3150/src/zeros3.go >ma3150/raw/experiment.blob
cd ma3150/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_scrub_{order,stock}_test.go);$GOMAXPROCS"
targets='^(TestMA3150.*|TestFB07.*)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=900s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=1100s
for p in focus race;do
 grep -q 'MA3150 canonical diagnostic oracle cases=32' "../raw/$p.log"
 grep -q 'MA3150 canonical native prefix passes=16' "../raw/$p.log"
 grep -q '^--- PASS: TestFB07PhysicalRepairPublicationCut' "../raw/$p.log"
done
grep -h 'MA3150 canonical' ../raw/{focus,race}.log >../raw/byte-proof.txt
printf '0\n' >../run.exit
