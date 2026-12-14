#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
[[ "$(cat ma3148/run.exit 2>/dev/null)" == 0 ]] || exit 75
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3169/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2750000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3169/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=384MiB GOFLAGS="-p=1 -buildvcs=false" MA3148_FIXTURES="$r/ma3148" MA3148_ARM=0
owner="$r/ma3121/upstream/zeros3.go"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3169/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3169/src/$n"
done
test ! -L ma3169/src/zeros3.go
python3 ma3169/generate.py "$owner" ma3148/pressure_test.go ma3169/src
gofmt -w ma3169/src/{zeros3.go,audit_warm_coverage_test.go}
cd ma3169/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_warm_coverage_test.go ../../ma3148/raw/{tarball-lock.json,manifest.tsv});$GOMAXPROCS;$GOMEMLIMIT"
run_phase native ../raw/native.log go test -short -v -run '^TestMA3169WarmCoverage$' -count=1 -timeout=340s
grep -q 'MA3169 exact reopened optimizer output' ../raw/native.log
printf '0\n' >../run.exit
