#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
repo=$(realpath "${1:?path to a clone containing DF39}")
mode=${2:-native}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p base raw tmp
git -C "$repo" show "$pin:zeros3.go" >base/zeros3.go
sed -n '97357,98531p' base/zeros3.go >base/scope.go.txt
sha256sum -c raw/scope.sha256
export GOFLAGS=${GOFLAGS:--p=1}
export GOGC=${GOGC:-54}
export GOMAXPROCS=${GOMAXPROCS:-2}
cpu=()
if [[ -n "${MA68_CPUS:-}" ]]; then cpu=(taskset -c "$MA68_CPUS"); fi
build(){ "${cpu[@]}" code/build.sh "$@"; }
src(){ cd "tmp/$1"; shift; "${cpu[@]}" go test "$@"; }
run(){ local k=$1; shift; "${cpu[@]}" "$k" -test.v -test.timeout=18m "$@"; }
selected=tail,append,seal,filter,compact,history,density
case "$mode" in
 native)
  build stock selected
  for k in stock selected; do
    cp code/ma68_actual_test.go "tmp/$k/"
    (src "$k" -c -o actual.test zeros3.go ma68_native_test.go ma68_dense_test.go ma68_actual_test.go)
    opts=(); [[ "$k" != selected ]] || opts=(MA68_EXPECT_DENSE=1 MA68_EXPECT_TAIL=1 MA68_EXPECT_HISTORY=1)
    env "${opts[@]}" "${cpu[@]}" "tmp/$k/actual.test" -test.v -test.run '^TestMA68' >"raw/reproduce-native-$k.txt"
  done
  ;;
 bench)
  build stock append seal combined reuse
  env -u GOGC code/matrix.sh
  for k in stock reuse; do
   cp code/ma68_reuse_test.go "tmp/$k/"
   (src "$k" -c -o reload.test zeros3.go ma68_native_test.go ma68_reuse_test.go)
  done
  for i in 1 2 3 4 5; do
   variants=(stock reuse); [[ $((i%2)) == 1 ]] || variants=(reuse stock)
   for k in "${variants[@]}"; do
    env -u GOGC "${cpu[@]}" "tmp/$k/reload.test" -test.run '^$' -test.bench '^BenchmarkMA68ActiveReload$' -test.benchtime=100ms >"raw/reuse-$i-$k.txt"
   done
  done
  for k in native append seal reuse; do python3 code/summarize.py raw "$k" >"raw/$k-summary.csv"; done
  ;;
 qualify)
  build full
  mkdir -p tmp/root-qual
  git -C "$repo" archive "$pin" | tar -x -C tmp/root-qual --wildcards 'zeros3_*test.go' 'go.mod'
  cp tmp/full/zeros3.go tmp/root-qual/
  cp code/ma68_*.go tmp/root-qual/
  (src root-qual -c -o ../root.test)
  MA68_EXPECT_DENSE=1 MA68_EXPECT_TAIL=1 MA68_EXPECT_HISTORY=1 run tmp/root.test -test.run '^Test(MA68|B9(FrameScan|GroupedLifecycle|MixedLegacyAndGrouped|GroupFaults|OnlineMaintenance|ConcurrentGrouped|CrossProcess|CrashMatrix|ActiveGroupReclaimed)$)' >raw/reproduce-qualification.txt
  mkdir -p tmp/pristine
  python3 code/candidates.py base/zeros3.go tmp/pristine/zeros3.go "$selected"
  gofmt -w tmp/pristine/zeros3.go
  go vet tmp/pristine/zeros3.go
  go build -o tmp/pristine/zeros3 tmp/pristine/zeros3.go
  ;;
 race)
  build selected
  cp code/{ma68_actual_test.go,ma68_density_edges_test.go} tmp/selected/
  (src selected -race -c -o selected-race.test zeros3.go ma68_native_test.go ma68_dense_test.go ma68_density_edges_test.go ma68_actual_test.go)
  MA68_EXPECT_DENSE=1 MA68_EXPECT_TAIL=1 MA68_EXPECT_HISTORY=1 run tmp/selected/selected-race.test -test.run '^TestMA68' >raw/reproduce-race.txt
  ;;
 *) echo "unknown reproduction mode: $mode" >&2; exit 2 ;;
esac
