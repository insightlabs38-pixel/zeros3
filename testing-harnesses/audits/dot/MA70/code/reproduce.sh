#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
repo=$(realpath "${1:?read-only clone containing DF39}")
mode=${2:-Exact}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p base raw tmp
git -C "$repo" show "$pin:zeros3.go" >base/zeros3.go
sed -n '99476,100148p' base/zeros3.go >base/scope.go.txt
sha256sum -c raw/source.sha256
export GOFLAGS=${GOFLAGS:--p=1} GOMAXPROCS=${GOMAXPROCS:-2} LR43_FIXTURES="$PWD/tmp/fixtures"
if [[ ! -f "$LR43_FIXTURES/linux-amd64-v2-linked.bin" ]]; then
  python3 ../MA69/code/fixtures.py "$LR43_FIXTURES" "$(dirname "$(command -v go)")/gofmt" >raw/fixtures.txt
fi
(cd "$LR43_FIXTURES"; sha256sum -c "$OLDPWD/raw/fixtures.sha256")
build(){ bash code/build.sh "$@"; }
cache=ring+fuse+crc+fillcrc
bits=match+seed+hint+shift
parent=ring,crc,fillcrc,match,seed,shift,range
range_build() {
  for v in "$@"; do
    mkdir -p "tmp/$v"
    local flags=${v//+/,}
    python3 code/candidates.py base/zeros3.go "tmp/$v/zeros3.go" "$flags"
    gofmt -w "tmp/$v/zeros3.go"
    cp code/{ma70_test.go,native_test.go,ma70_bit_range_test.go} "tmp/$v/"
    (cd "tmp/$v"; go test -c -o ranges.test zeros3.go ma70_test.go native_test.go ma70_bit_range_test.go)
  done
}
case "$mode" in
Exact)
  build stock "$cache" "$bits"
  for v in stock "$cache" "$bits"; do
    "tmp/$v/engine.test" -test.run '^TestMA70' -test.v >"raw/exact-$v.txt"
  done
  diff -u <(grep 'prog shape' raw/exact-stock.txt | sed 's/^.*prog /prog /') <(grep 'prog shape' "raw/exact-$bits.txt" | sed 's/^.*prog /prog /')
  range_build stock 'shift+range'
  for v in stock 'shift+range'; do
    "tmp/$v/ranges.test" -test.run '^TestMA70BitRange$' -test.v >"raw/reproduced-range-$v.txt"
  done
  ;;
Bench)
  build stock ring fuse crc crcvalidate "$cache" "$bits"
  range_build stock 'shift+range' 'seed+cardinal' "$bits"
  for round in 1 2 3; do
    for v in stock ring fuse crc crcvalidate "$cache" "$bits"; do
      echo "variant=$v round=$round"
      env -u GOGC "tmp/$v/engine.test" -test.run '^$' -test.bench '^BenchmarkMA70(NativeHot|GhostScan|ApplyBitFrame|BuildIndex)$' -test.benchtime 180ms
    done
    for v in stock 'shift+range' 'seed+cardinal' "$bits"; do
      echo "variant=$v round=$round range binary"
      env -u GOGC "tmp/$v/ranges.test" -test.run '^$' -test.bench '^BenchmarkMA70(BitRange|IndexCorpus)$' -test.benchtime 180ms
    done
  done
  ;;
Race)
  mkdir -p "tmp/$cache"
  python3 code/candidates.py base/zeros3.go "tmp/$cache/zeros3.go" "${cache//+/,}"
  cp code/{ma70_test.go,native_test.go,ma70_race_test.go} "tmp/$cache/"
  (cd "tmp/$cache"; go test -race -run '^TestMA70(NativeCacheRace|CorruptFlight|GhostFIFO)$' -v zeros3.go ma70_test.go native_test.go ma70_race_test.go)
  ;;
Root)
  mkdir -p tmp/root
  git -C "$repo" archive "$pin" | tar -x -C tmp/root --wildcards 'zeros3_*test.go' 'go.mod'
  python3 code/candidates.py base/zeros3.go tmp/root/zeros3.go "$parent"
  python3 ../MA69/code/prepare_b9.py tmp/root/zeros3_b9_test.go
  (cd tmp/root; go test -run '^Test(B9WindowCache|GF2ShiftedProgram|GF2NativeAuthority|GF2NativeCrashBoundaries)$' -v)
  go vet tmp/root/zeros3.go
  go build -o tmp/root/zeros3 tmp/root/zeros3.go
  ;;
*) exit 2 ;;
esac
