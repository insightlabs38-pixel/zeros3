#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
test "$(cat ma3164/run.exit)" = 0
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3167/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2800000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3167/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA3167_FIXTURES="$r"
owner="$r/ma3121/upstream/zeros3.go"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
sha256sum -c ma3131/fixtures.sha256
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3167/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3167/src/$n"
done
python3 ma3167/generate.py ma3164/native_test.go ma3167/src/audit_file_transfer_test.go
test ! -L ma3167/src/zeros3.go
cp "$owner" ma3167/src/zeros3.go
test "$(git hash-object ma3167/src/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
python3 ma3164/generate.py "$owner" ma3167/src/audit_file_arms_test.go
gofmt -w ma3167/src/audit_file_arms_test.go
cd ma3167/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_file_*_test.go ../../ma3131/fixtures.sha256);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA3167IndependentLocalRepair$' -count=1 -timeout=900s
grep -q 'MA3167 exact independent whole repairs=18' ../raw/focus.log
test "$(grep -c MA3164_LANE ../raw/focus.log)" = 18
python3 ../../ma3164/summarize.py ../raw/focus.log >../raw/paired.json
printf '0\n' >../run.exit
