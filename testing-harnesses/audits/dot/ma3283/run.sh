#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3283/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3259/run.exit)" = 0
test "$(cat ma3277/run.exit)" = 0
test "$(git hash-object ma3259/upstream/zeros3.go)" = aa73397937384e88f2646b2417ef8ce3327ffb0d
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1800000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3283/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go}; do ln -sfn "$f" ma3283/src/; done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go; do ln -sfn "$r/ma3121/upstream/$n" "ma3283/src/$n"; done
for n in zeros3_df97_test.go zeros3.go; do
  test ! -L "ma3283/src/$n"
  cp "ma3259/upstream/$n" "ma3283/src/$n"
done
python3 ma3283/build-test.py ma3277/ma3277_test.go ma3283/src/audit_compact_dag_test.go
python3 ma3283/generate.py ma3277/ma3277_order.go.txt ma3283/tmp/orders.go.txt
{ printf 'package main\nimport "math"\n'; cat ma3283/tmp/orders.go.txt; } >ma3283/src/audit_order_arena_test.go
cd ma3283/src
gofmt -w audit_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA3283OrderExact$' -count=1 -timeout=120s
run_phase benchmark ../raw/bench.log go test -run '^$' -bench '^BenchmarkMA3283' -count=3 -benchmem -benchtime=45ms -timeout=300s
run_phase race ../raw/race.log go test -short -race -v -run '^TestMA3283OrderExact$' -count=1 -timeout=120s
for p in focus race; do grep -q 'MA3283 exact orders=180' "../raw/$p.log"; done
printf '0\n' >../run.exit
