#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
test "$(cat ma3144/run.exit)" = 0
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3156/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2800000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3156/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA3156_FIXTURES="$r" ZEROS3_PACK_WINDOWS=0 ZEROS3_ARCHIVE_WORK_PRICE=""
owner="$r/ma3121/upstream/zeros3.go"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
sha256sum -c ma3131/fixtures.sha256
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3156/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3156/src/$n"
done
cp ma3156/native_test.go ma3156/src/audit_real_whole_test.go
test ! -L ma3156/src/zeros3.go
python3 ma3144/generate.py "$owner" ma3156/src/zeros3.go
gofmt -w ma3156/src/zeros3.go
git hash-object ma3156/src/zeros3.go >ma3156/raw/experiment.blob
cd ma3156/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_real_whole_test.go ../../ma3131/fixtures.sha256);$GOMAXPROCS"
run_phase replay ../raw/replay.log go test -short -v -run '^TestMA3156WholeRealArchive$' -count=1 -timeout=780s
grep -q 'MA3156 exact real whole-source outputs=135' ../raw/replay.log
test "$(grep -c MA3156_LANE ../raw/replay.log)" = 45
printf '0\n' >../run.exit
