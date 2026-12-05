#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
repo=$(realpath "${1:?path to read-only clone containing DF39}")
mode=${2:-native}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p base raw tmp
git -C "$repo" show "$pin:zeros3.go" >base/zeros3.go
sed -n '98532,99475p' base/zeros3.go >base/scope.go.txt
sha256sum -c raw/scope.sha256
export GOFLAGS=${GOFLAGS:--p=1}
export GOMAXPROCS=${GOMAXPROCS:-2}
cpu=()
[[ -z "${MA69_CPUS:-}" ]] || cpu=(taskset -c "$MA69_CPUS")
python3 code/fixtures.py tmp/fixtures "$(dirname "$(command -v go)")/gofmt" >raw/fixtures.txt
export MA69_FIXTURES="$PWD/tmp/fixtures"
build(){ "${cpu[@]}" code/build.sh "$@"; }
run(){ local k=$1; shift; "${cpu[@]}" "$k" -test.v -test.timeout=18m "$@"; }
full=stage,clip,ptrs,unique,unitload,restart,halo,prefix,scratch
case "$mode" in
native)
 build stock combined full norm-final
 run tmp/stock/engine.test -test.run '^TestMA69Native$' >raw/test-stock.txt
 MA69_TIGHT_CLIP=1 MA69_TIGHT_PREFIX=1 run tmp/full/engine.test -test.run '^TestMA69' >raw/test-full.txt
 diff -u <(grep -o 'identities .*' raw/test-stock.txt) <(grep -o 'identities .*' raw/test-full.txt)
 for k in stock norm-final; do
  cp code/ma69_storage_test.go "tmp/$k/"
  (cd "tmp/$k"; "${cpu[@]}" go test -c -o storage.test zeros3.go ma69_test.go ma69_storage_test.go)
  run "tmp/$k/storage.test" -test.run '^TestMA69DeltaEconomics$' >"raw/storage-$k.txt"
 done
 diff -u <(grep -o 'delta_envelope .*' raw/storage-stock.txt) <(grep -o 'delta_envelope .*' raw/storage-norm-final.txt)
 if command -v cc >/dev/null; then code/c-control.sh; fi
 ;;
bench)
 build stock combined stage norm-final clip read cold-stock unitload
 env -u GOGC code/matrix.sh stock combined
 env -u GOGC code/matrix.sh stock stage '^BenchmarkMA69Construction$'
 env -u GOGC code/matrix.sh stock norm-final '^BenchmarkMA69Normalize$'
 env -u GOGC code/matrix.sh clip read '^BenchmarkMA69Reads$'
 env -u GOGC code/matrix.sh cold-stock unitload '^BenchmarkMA69ColdTable$'
 python3 code/summarize.py raw >raw/matrix.csv
 ;;
qualify|race)
 build full
 mkdir -p tmp/root-qual
 git -C "$repo" archive "$pin" | tar -x -C tmp/root-qual --wildcards 'zeros3_*test.go' 'go.mod'
 cp tmp/full/zeros3.go tmp/root-qual/
 cp code/ma69_*.go tmp/root-qual/
 python3 code/prepare_b9.py tmp/root-qual/zeros3_b9_test.go
 if [[ "$mode" = qualify ]]; then
  (cd tmp/root-qual; "${cpu[@]}" go test -c -o ../root.test)
  MA69_TIGHT_CLIP=1 MA69_TIGHT_PREFIX=1 run tmp/root.test -test.run '^Test(MA69|B9(ExeNormalizeExact|ExeMalformed|ExeRepresentation|ExeRestoreEdges|WindowCache)$)' >raw/root-tests-qualified.txt
  ! grep -q '^--- SKIP: TestB9' raw/root-tests-qualified.txt
  go vet tmp/full/zeros3.go
  go build -o tmp/full/zeros3 tmp/full/zeros3.go
 else
  (cd tmp/root-qual; "${cpu[@]}" go test -race -c -o ../root-race.test)
  MA69_TIGHT_CLIP=1 MA69_TIGHT_PREFIX=1 run tmp/root-race.test -test.run '^Test(MA69|B9(ExeNormalizeExact|ExeMalformed|ExeRestoreEdges)$)' >raw/race.txt
 fi
 ;;
*) echo "unknown mode $mode" >&2; exit 2 ;;
esac
