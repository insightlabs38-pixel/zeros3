#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3174/run.exit || exit 0
pins=()
if [[ -n "${AUDIT_QUEUE_PINS:-}" ]];then pins=(--pins "$AUDIT_QUEUE_PINS");fi
python3 run-tools/check-stage-receipts.py "$r" "${pins[@]}" ma3169
test -s ma3148/raw/manifest.tsv
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3100000000 --age-hours .60
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3174/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA3148_FIXTURES="$r/ma3148"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3174/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3174/src/$n";done
test ! -L ma3174/src/zeros3.go
python3 ma3174/generate.py ma3121/upstream/zeros3.go ma3148/pressure_test.go ma3174/src
cd ma3174/src
gofmt -w zeros3.go audit_npm_estimate_trim_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_npm_estimate_trim_test.go ../../ma3148/raw/{tarball-lock.json,manifest.tsv});$GOMAXPROCS"
run_phase build ../raw/build.log go test -c -o ../tmp/pressure.test
test -x ../tmp/pressure.test
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/pressure.test);384MiB"
for label in stock compact reference;do
 arm=0;[[ "$label" != compact ]]||arm=1
 run_phase "$label" "../raw/$label.log" env GOMEMLIMIT=384MiB MA3148_ARM="$arm" ../tmp/pressure.test -test.short -test.v -test.run '^TestMA3174NPMEstimateTrim$' -test.timeout=340s
done
grep -h MA3174_RESULT ../raw/{stock,compact,reference}.log >../raw/measurements.txt
test "$(wc -l <../raw/measurements.txt)" = 3
for field in outcome applied written keys versions;do
 test "$(grep -oE "$field=[a-f0-9]+" ../raw/measurements.txt | sort -u |wc -l)" = 1
done
printf '0\n' >../run.exit
