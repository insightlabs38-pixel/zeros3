#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
[[ "$(cat ma3176/run.exit 2>/dev/null)" == 0 ]] || exit 75
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3180/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2750000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3180/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" 
owner="$r/ma3121/upstream/zeros3.go"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3180/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3180/src/$n"
done
test ! -L ma3180/src/zeros3.go
sha256sum -c ma3131/fixtures.sha256
python3 ma3180/generate.py "$owner" ma3163/profile_test.go ma3180/src
gofmt -w ma3180/src/{zeros3.go,audit_cap_replay_test.go}
cd ma3180/src
export MA3163_FIXTURES="$r" ZEROS3_PACK_WINDOWS=0 ZEROS3_ARCHIVE_WORK_PRICE=""
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_cap_replay_test.go ../../ma3131/fixtures.sha256);$GOMAXPROCS"
run_phase native ../raw/native.log go test -short -v -run '^TestMA3180PieceCapReplay$' -count=1 -timeout=340s
test "$(grep -c 'MA3180_LANE' ../raw/native.log)" = 20
grep -q 'MA3180 exact materializations=20' ../raw/native.log
printf '0\n' >../run.exit
