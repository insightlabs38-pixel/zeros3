#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f lr797/run.exit || exit 0
test "$(cat lr792/run.exit)" = 0
export TMPDIR="$r/lr797/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2
export MA2688_CMAKE="$r/lr735/fixture/cmake-4.3.6.tar.gz" MA2694_CMAKE="$r/lr735/fixture/cmake-4.3.5.tar.gz" MA2694_CURL="$r/lr735/fixture/curl-8.23.0.tar.gz"
cp lr792/src/{stock.go,sort_plan_test.go,widths_test.go} ma2694/guard_test.go lr797/src/
gofmt -w lr797/paired_width_test.go
cp lr797/paired_width_test.go lr797/src/
. ./run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr797/src/*.go "$MA2688_CMAKE" "$MA2694_CMAKE" "$MA2694_CURL");$GOMAXPROCS"
cd lr797/src
files=(stock.go sort_plan_test.go widths_test.go guard_test.go paired_width_test.go)
run_phase focus ../raw/focus.log go test "${files[@]}" -v -run '^TestLR797AuthenticWidthHoldouts$'
if [[ ! -x ../tmp/width.test ]];then
 run_phase build ../raw/build.log go test -c -o ../tmp/width.test "${files[@]}"
fi
for lane in MA2694_CURL MA2694_CMAKE MA2688_CMAKE;do
 export LR797_LANE="$lane"
 for i in 0 1 2 3 4 5 6;do
  case $((i%3)) in 0) order=(w8 w10 w12);;1) order=(w10 w12 w8);;2) order=(w12 w8 w10);;esac
  for n in "${order[@]}";do
   run_phase "$lane-$i-$n" "../raw/$lane-$i-$n.log" ../tmp/width.test -test.run '^$' -test.bench "^BenchmarkLR797AuthenticWidth$/^$n$" -test.benchmem -test.benchtime=140ms -test.count=1
  done
 done
done
python3 ../summarize.py ../raw >../raw/summary.json
run_phase race ../raw/race.log go test -race "${files[@]}" -v -run '^TestLR797AuthenticWidthHoldouts$'
printf '0\n' >../run.exit
