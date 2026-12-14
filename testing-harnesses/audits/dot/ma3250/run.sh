#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3250/run.exit || exit 0
. ./run-tools/run_phase.sh
for stage in ma3231 ma3238 ma3245;do test "$(cat "$stage/run.exit")" = 0;done
test "$(git hash-object ma3211/src/zeros3.go)" = "$(cat ma3211/raw/engine.blob)"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2350000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3250/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3250/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3250/src/$n";done
test ! -L ma3250/src/zeros3.go
cp "$r/ma3231/src/zeros3.go" ma3250/src/zeros3.go
python3 ma3250/build-test.py ma3245/src/audit_packed_expiry_reclaim_test.go ma3250/src/audit_packed_expiry_reclaim_test.go
gofmt -w ma3250/src/audit_packed_expiry_reclaim_test.go
cd ma3250/src
gofmt -w zeros3.go audit_packed_expiry_reclaim_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -v -run '^TestMA3250' -count=1 -timeout=250s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA3250' -count=1 -timeout=260s
for p in focus race;do test "$(grep -c 'MA3250 exact target=' "../raw/$p.log")" = 2;done
printf '0\n' >../run.exit
