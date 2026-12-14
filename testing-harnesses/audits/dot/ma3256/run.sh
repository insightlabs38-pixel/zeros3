#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3256/run.exit || exit 0
. ./run-tools/run_phase.sh
for n in 3233 3235 3241 3249 3253;do test "$(cat ma$n/run.exit)" = 0;done
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2350000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3256/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3256/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3256/src/$n";done
test ! -L ma3256/src/zeros3.go
python3 ma3256/generate.py ma3249/src/zeros3.go ma3256/src/zeros3.go
python3 ma3256/build-test.py ma3249/src/audit_signed_first_page_test.go ma3256/src/audit_signed_first_page_test.go ma3249/ma3249_test.go ma3256/src/audit_reserve_density_test.go
cd ma3256/src
gofmt -w zeros3.go audit_*test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -v -run '^TestMA3256' -count=1 -timeout=250s
run_phase bench ../raw/bench.log go test -run "^$" -bench "^BenchmarkMA3256" -count=3 -benchmem -benchtime=60ms -timeout=250s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA3256' -count=1 -timeout=260s
test "$(grep -c 'MA3256 gap_ms=' ../raw/focus.log)" = 64
test "$(grep -c 'MA3256 gap_ms=' ../raw/race.log)" = 16
printf '0\n' >../run.exit
