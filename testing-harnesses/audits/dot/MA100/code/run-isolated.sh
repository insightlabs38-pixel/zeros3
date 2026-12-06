set -eu
cd "$1"
s="$PWD"
export PATH="$2/toolchain/go/bin:$PATH" GOCACHE="$2/cache" GOFLAGS=-p=1 GOGC=70 GOMAXPROCS=2
mkdir -p iso-bench
for v in base fast pair work splitpack class classsort; do
 mkdir -p "iso/$v"
 case "$v" in
 splitpack) [ -s "$v/zeros3.go" ] || { mkdir -p "$v"; python variants.py base/zeros3.go "$v/zeros3.go" split pack; };;
 esac
 python isolate.py "$v/zeros3.go" "iso/$v/selected.go"
 sed -n '/^var ma100Out/,$p' oracle/ma100_test.go >"iso/$v/b.tmp"
 { echo 'package main'; echo 'import ("fmt";"testing";"math/rand";"crypto/sha256")'; sed -n '/^func ma100IDs/,/^func ma100Err/{/^func ma100Err/d;p;}' oracle/ma100_test.go; cat "iso/$v/b.tmp"; sed -n '/^var ma100Class/,$p' oracle/native100_test.go; } >"iso/$v/bench_test.go"
 (cd "iso/$v"; taskset -c 2 go test -c -o "$s/iso/$v/isolated.test" selected.go bench_test.go)
done
for i in 0 1 2; do
 for v in base fast pair work splitpack class classsort; do
  taskset -c 8 env GOMAXPROCS=1 GOGC=100 "iso/$v/isolated.test" -test.run '^$' -test.bench '^BenchmarkMA100(Components|Class|Prefix)$' -test.benchtime=30ms -test.benchmem >"iso-bench/$v-$i.txt"
 done
done
