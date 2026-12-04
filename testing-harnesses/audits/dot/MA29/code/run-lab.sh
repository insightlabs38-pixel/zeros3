#!/usr/bin/env bash
set -euo pipefail
go=$(command -v "${GO:-go}")
mkdir -p raw variants
for spec in stock: initial:varint,index,owners,fifo,rw path:path no-rw:varint,index,owners,fifo index-only:index owners-only:owners; do
 v=${spec%%:*}; flags=${spec#*:}; mkdir -p "run-$v"
 cp go.mod ma29_test.go "run-$v/"
 if [[ $v = stock ]]; then ln -sf ../zeros3.go "run-$v/zeros3.go"; else
  python3 variants.py zeros3.go "variants/$v.go" "$flags"
  "${go%/*}/gofmt" -w "variants/$v.go"
  ln -sf "../variants/$v.go" "run-$v/zeros3.go"
 fi
 (cd "run-$v"; "$go" test -c -o "../variants/$v.test")
done
variants/initial.test -test.run '^TestMA29' > raw/initial-controls.log
for i in 1 2 3 4 5; do
 for v in $([[ $((i%2)) == 1 ]] && echo 'stock initial path no-rw' || echo 'no-rw path initial stock'); do
  GOMAXPROCS=4 variants/$v.test -test.run '^$' -test.bench '^BenchmarkMA29/' -test.benchtime=65ms -test.count=1 > "raw/lab-$v-$i.log"
 done
done
for i in 1 2 3 4 5; do
 for v in $([[ $((i%2)) == 1 ]] && echo 'stock initial no-rw index-only owners-only' || echo 'owners-only index-only no-rw initial stock'); do
  GOMAXPROCS=1 variants/$v.test -test.run '^$' -test.bench 'BenchmarkMA29/(CacheHit|Owners|Index)' -test.benchtime=65ms -test.count=1 > "raw/isolated-$v-$i.log"
 done
done
