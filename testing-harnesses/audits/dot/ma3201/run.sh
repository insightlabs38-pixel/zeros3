#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3201/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3200/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2450000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3201/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=2500MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3201/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3201/src/$n";done
test ! -L ma3201/src/zeros3.go
cp ma3200/src/zeros3.go ma3201/src/zeros3.go
python3 ma3201/build-test.py ma3191/native_test.go ma3197/payload.in ma3201/src/audit_stale_packed_advice_test.go
sha256sum -c lr871/archive-inputs.sha256
export MA3197_ROOT="$r"
cd ma3201/src
gofmt -w audit_stale_packed_advice_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_stale_packed_advice_test.go ../../lr871/archive-inputs.sha256);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA3201LostReadOnlyCache$' -count=1 -timeout=210s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA3201LostReadOnlyCache$' -count=1 -timeout=280s
for lane in focus race;do grep -q 'MA3201 exact expired packed-reader fallback' "../raw/$lane.log";done
printf '0\n' >../run.exit
