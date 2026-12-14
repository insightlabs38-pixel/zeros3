#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
pins=()
if [[ -n "${AUDIT_QUEUE_PINS:-}" ]];then pins=(--pins "$AUDIT_QUEUE_PINS");fi
python3 run-tools/check-stage-receipts.py "$r" "${pins[@]}" ma3180
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3182/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2750000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3182/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" 
owner="$r/ma3121/upstream/zeros3.go"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3182/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3182/src/$n"
done
test ! -L ma3182/src/zeros3.go
sha256sum -c ma3131/fixtures.sha256
python3 ma3182/generate.py "$owner" ma3163/profile_test.go ma3182/src
gofmt -w ma3182/src/{zeros3.go,audit_cap_replay_test.go}
cd ma3182/src
export MA3163_FIXTURES="$r" ZEROS3_PACK_WINDOWS=0 ZEROS3_ARCHIVE_WORK_PRICE=""
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_cap_replay_test.go ../../ma3131/fixtures.sha256);$GOMAXPROCS"
run_phase native ../raw/native.log go test -short -v -run '^TestMA3182LibarchiveCaps$' -count=1 -timeout=340s
test "$(grep -c 'MA3182_LANE' ../raw/native.log)" = 24
grep -q 'MA3182 exact materializations=36' ../raw/native.log
printf '0\n' >../run.exit
