#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
test "$(cat ma3143/run.exit)" = 0
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3155/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2800000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3155/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576
owner="$r/ma3121/upstream/zeros3.go"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3155/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3155/src/$n"
done
cp ma3155/native_test.go ma3155/src/audit_signed_donor_test.go
test ! -L ma3155/src/zeros3.go
python3 ma3155/generate.py "$owner" ma3143/generate.py ma3155/src/zeros3.go ma3155/src/audit_donor_arms_test.go
gofmt -w ma3155/src/zeros3.go ma3155/src/audit_donor_arms_test.go
git hash-object ma3155/src/zeros3.go >ma3155/raw/experiment.blob
cd ma3155/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_{signed_donor,donor_arms}_test.go);$GOMAXPROCS"
targets='^(TestMA3155.*|TestFB07.*)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=900s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=1100s
for p in focus race;do
 grep -q 'MA3155 exact real donor lanes=2' "../raw/$p.log"
 grep -q '^--- PASS: TestFB07PhysicalRepairPublicationCut' "../raw/$p.log"
done
grep -h 'MA3155_LANE' ../raw/{focus,race}.log >../raw/byte-proof.txt
printf '0\n' >../run.exit
