#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
repo=$(realpath "${1:?local read-only clone containing the DF39 commit}")
mode=${2:-Native}
case "$mode" in Native|Race|Costs|Pressure|Bench|Root) ;; *) exit 2 ;; esac
mkdir -p base raw tmp
git -C "$repo" show a87a40f288f58495b4ec8049522ff31cd2fb4d43:zeros3.go >base/zeros3.go
sha256sum -c raw/source.sha256
export GOFLAGS=${GOFLAGS:--p=1} GOMAXPROCS=${GOMAXPROCS:-2}
export LR43_FIXTURES="$PWD/tmp/fixtures"
if [[ ! -f "$LR43_FIXTURES/linux-amd64-v2-linked.bin" && -f ../MA69/code/fixtures.py ]]; then
  python3 ../MA69/code/fixtures.py "$LR43_FIXTURES" "$(dirname "$(command -v go)")/gofmt" >raw/fixture-build.txt
fi
sha256sum -c raw/input-binaries.sha256
case "$mode" in
Native)
  bash code/build.sh stock fit stock-clip fit-clip count-clip adaptive-clip aware-clip shared-clip
  for v in stock fit stock-clip fit-clip count-clip adaptive-clip aware-clip shared-clip; do
    for k in exe gofmt gzip zip-stored zip-deflate; do
      s=
      if [[ "$k" == zip-deflate ]]; then s=twice; fi
      LR43_KIND=$k LR43_SHAPE=$s "tmp/$v/engine.test" -test.v -test.run '^TestLR43NativeTrace$' >"raw/trace-$v-$k.txt"
    done
  done
  ;;
Costs)
  bash code/build.sh stock stock-clip
  for v in stock stock-clip; do
    "tmp/$v/engine.test" -test.v -test.run '^TestLR43NativeCosts$' >"raw/costs-$v.txt"
    python3 code/cost_model.py "raw/costs-$v.txt" >"raw/model-$v.jsonl"
  done
  ;;
Race)
  bash code/build.sh stock fit stock-clip fit-clip shared-clip
  bash code/qualify.sh
  v=shared-clip
  cp code/lr43_{sync,share}_test.go "tmp/$v/"
  (cd "tmp/$v"; LR43_MODE=$v go test -race -run '^TestLR43(FitTailAndConcurrent|ExactSliceFlight)$' -v zeros3.go lr43_test.go lr43_sync_test.go lr43_share_test.go)
  ;;
Pressure)
  bash code/build.sh stock-clip aware-clip
  for v in stock-clip aware-clip; do
    cp code/lr43_pressure_test.go "tmp/$v/"
    (cd "tmp/$v"; go test -run '^TestLR43NativePressure$' -v zeros3.go lr43_test.go lr43_pressure_test.go)
  done
  ;;
Bench)
  bash code/build.sh stock-clip fit-clip shared-clip
  for v in stock-clip fit-clip shared-clip; do
    cp code/lr43_bench_test.go "tmp/$v/"
    (cd "tmp/$v"; go test -c -o oversize.test zeros3.go lr43_test.go lr43_bench_test.go)
  done
  for round in 1 2 3; do
    for v in stock-clip fit-clip shared-clip; do
      echo "variant=$v run=$round"
      env -u GOGC "tmp/$v/oversize.test" -test.run '^$' -test.bench '^BenchmarkLR43Oversized' -test.benchtime 150ms
    done
  done
  ;;
Root)
  bash code/build.sh shared-clip
  mkdir -p tmp/root-qualified
  git -C "$repo" archive a87a40f288f58495b4ec8049522ff31cd2fb4d43 |
    tar -x -C tmp/root-qualified --wildcards 'zeros3_*test.go' 'go.mod'
  cp tmp/shared-clip/zeros3.go tmp/root-qualified/
  python3 ../MA69/code/prepare_b9.py tmp/root-qualified/zeros3_b9_test.go
  (cd tmp/root-qualified; go test -run '^TestB9WindowCache$' -v) >raw/b9-window.txt
  ! grep -q '^--- SKIP: TestB9WindowCache' raw/b9-window.txt
  ;;
esac
