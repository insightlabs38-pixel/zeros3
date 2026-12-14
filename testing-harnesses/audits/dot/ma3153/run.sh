#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3153/run.exit || exit 0
test "$(cat ma3121/run.exit)" = 0
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3153/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576
owner="$r/ma3121/upstream/zeros3.go"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3153/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3153/src/$n"
done
# The pinned engine embeds its own source. Retain a regular, exact copy.
if [[ -L ma3153/src/zeros3.go ]];then rm -- ma3153/src/zeros3.go;fi
test ! -L ma3153/src/zeros3.go
cp "$owner" ma3153/src/zeros3.go
test "$(git hash-object ma3153/src/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
cp ma3153/native_test.go ma3153/src/audit_scrub_cursor_test.go
cd ma3153/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_scrub_cursor_test.go);$GOMAXPROCS"
targets='^(TestMA3153ScrubAcrossPublish|TestFB07ScrubPhysicalDamageAndResume)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=900s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=1100s
for p in focus race;do
 grep -q 'MA3153 exact native membership cases=3' "../raw/$p.log"
 grep -q 'name=before partial_packs=2 final_packs=3 outside_previous_cursor=1' "../raw/$p.log"
done
grep -h 'MA3153_LANE' ../raw/{focus,race}.log >../raw/native-coverage.txt
printf '0\n' >../run.exit
