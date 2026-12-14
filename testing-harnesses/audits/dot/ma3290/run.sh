#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3290/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3266/run.exit)" = 0
test "$(cat ma3281/run.exit)" = 0
test "$(git hash-object ma3266/src/zeros3.go)" = cd577c42b01d5efc852a140a5f90dc27e89dbb69
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1850000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3290/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go}; do ln -sfn "$f" ma3290/src/; done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go; do ln -sfn "$r/ma3121/upstream/$n" "ma3290/src/$n"; done
test ! -L ma3290/src/zeros3.go
python3 ma3281/generate.py ma3266/src/zeros3.go ma3290/tmp/direct.go
python3 ma3290/generate.py ma3290/tmp/direct.go ma3290/src/zeros3.go
cp ma3266/src/{zeros3_df98_test.go,audit_hedge_clean_test.go} ma3290/src/
cp ma3281/ma3281_test.go ma3290/src/audit_direct_ready_test.go
cp ma3290/ma3290_test.go ma3290/src/audit_source_borrow_test.go
cp ma3281/ma3281_test.go ma3290/src/audit_direct_ready_test.go
cd ma3290/src
gofmt -w zeros3.go audit_*.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA3290PageSliceNeverMutated$' -count=1 -timeout=120s
run_phase bench ../raw/bench.log go test -run '^$' -bench '^BenchmarkMA3290' -count=3 -benchmem -benchtime=70ms -timeout=180s
run_phase race ../raw/race.log go test -short -race -v -run '^TestMA3290PageSliceNeverMutated$' -count=1 -timeout=145s
for p in focus race; do
  test "$(grep -c 'MA3266 exact grouped' "../raw/$p.log")" = 2
  grep -q 'MA3290 exact source slice' "../raw/$p.log"
done
printf '0\n' >../run.exit
