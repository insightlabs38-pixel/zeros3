#!/usr/bin/env bash
set -euo pipefail
go=$(command -v "${GO:-go}")
mkdir -p raw variants
for spec in stock: codec:rootcodec buf:rootbuf both:rootcodec,rootbuf; do
 v=${spec%%:*}; flags=${spec#*:}; mkdir -p "root-$v"
 cp go.mod root_test.go "root-$v/"
 if [[ $v = stock ]]; then ln -sf ../zeros3.go "root-$v/zeros3.go"; else
  python3 variants.py zeros3.go "variants/$v.go" "$flags"
  "${go%/*}/gofmt" -w "variants/$v.go"
  ln -sf "../variants/$v.go" "root-$v/zeros3.go"
 fi
 (cd "root-$v"; "$go" test -c -o "../variants/root-$v.test")
done
for v in stock codec buf both; do
 variants/root-$v.test -test.run '^TestMA29RootCodec$' -test.v > "raw/root-exact-$v.log"
done
for i in 1 2 3 4 5; do
 for v in $([[ $((i%2)) == 1 ]] && echo 'stock codec buf both' || echo 'both buf codec stock'); do
  GOMAXPROCS=4 variants/root-$v.test -test.run '^$' -test.bench '^BenchmarkMA29Root/' -test.benchtime=65ms -test.count=1 > "raw/root-$v-$i.log"
 done
done
