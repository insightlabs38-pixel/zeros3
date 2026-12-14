#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
[[ "$(cat ma3158/run.exit 2>/dev/null)" == 0 && "$(cat ma3165/run.exit 2>/dev/null)" == 0 ]] || exit 75
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3168/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2800000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3168/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
owner="$r/ma3121/upstream/zeros3.go"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3168/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3168/src/$n"
done
test ! -L ma3168/src/zeros3.go
cp "$owner" ma3168/src/zeros3.go
test "$(git hash-object ma3168/src/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
cp ma3147/transport_test.go ma3168/src/audit_bundle_transport_test.go
python3 ma3158/generate.py "$owner" ma3168/src/audit_bundle_proof_test.go ma3147/transport_test.go ma3158/native_test.go.in ma3168/src/audit_bundle_integration_test.go
python3 ma3165/generate.py ma3147/transport_test.go ma3165/native_test.go.in ma3168/src/audit_bundle_timing_test.go
python3 ma3168/generate.py ma3147/transport_test.go ma3168/native_test.go.in ma3168/src/audit_bundle_pilot_test.go
gofmt -w ma3168/src/audit_bundle_*_test.go
cd ma3168/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_bundle_*_test.go);$GOMAXPROCS"
run_phase native ../raw/native.log go test -short -v -run '^TestMA3168GuardedGroupedTiming$' -count=1 -timeout=900s
grep -q 'MA3168 exact shaped scrub passes=75' ../raw/native.log
(cd ..;python3 summarize.py raw/native.log >raw/paired.json)
printf '0\n' >../run.exit
