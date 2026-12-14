#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
test "$(cat ma3156/run.exit)" = 0
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3163/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2800000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3163/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA3163_FIXTURES="$r" ZEROS3_PACK_WINDOWS=0 ZEROS3_ARCHIVE_WORK_PRICE=""
owner="$r/ma3121/upstream/zeros3.go"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
sha256sum -c ma3131/fixtures.sha256
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3163/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3163/src/$n"
done
cp ma3163/profile_test.go ma3163/src/audit_materialization_profile_test.go
test ! -L ma3163/src/zeros3.go
cp "$owner" ma3163/src/zeros3.go
test "$(git hash-object ma3163/src/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
cd ma3163/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_materialization_profile_test.go ../../ma3131/fixtures.sha256);$GOMAXPROCS;profilerate=1"
run_phase profile ../raw/profile.log go test -short -v -run '^TestMA3163ReleaseAllocationAttribution$' -memprofilerate=1 -count=1 -timeout=1100s
run_phase buckets ../raw/buckets.log go test -short -v -run '^TestMA3163AggregatesSameStackSizeClasses$' -memprofilerate=1 -count=1 -timeout=60s
grep -q 'MA3163 exact aggregated same-stack bytes=786432' ../raw/buckets.log
grep -q 'MA3163 exact fully profiled materializations=2' ../raw/profile.log
test "$(grep -c MA3163_LANE ../raw/profile.log)" = 3
printf '0\n' >../run.exit
