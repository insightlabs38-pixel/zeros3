#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
[[ "$(cat ma3158/run.exit 2>/dev/null)" == 0 ]] || exit 75
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3170/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2750000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3170/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" 
owner="$r/ma3121/upstream/zeros3.go"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3170/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3170/src/$n"
done
test ! -L ma3170/src/zeros3.go
cp "$owner" ma3170/src/zeros3.go
python3 ma3170/generate.py ma3147/transport_test.go ma3170/src/audit_range_trace_test.go
gofmt -w ma3170/src/audit_range_trace_test.go
cd ma3170/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_range_trace_test.go);$GOMAXPROCS"
run_phase native ../raw/native.log go test -short -v -run '^TestMA3170SignedRangeTrace$' -count=1 -timeout=340s
grep -q 'MA3147 exact signed member bodies=72' ../raw/native.log
grep 'MA3170_RANGE' ../raw/native.log | sed 's/.*MA3170_RANGE //'>../raw/ranges.txt
test "$(wc -l <../raw/ranges.txt)" = 12
printf '0\n' >../run.exit
