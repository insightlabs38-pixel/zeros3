#!/usr/bin/env bash
set -euo pipefail
go=$(command -v "${GO:-go}")
export GOMAXPROCS=4
mkdir -p raw variants
for v in stock sized reuse reuse2;do
 mkdir -p "variants/lab-$v"
 p="variants/lab-$v/glue.go"
 cat > "$p" <<'X'
package main
import "io"
X
 if [[ $v = stock ]];then src=zeros3.go; echo 'func lr20Start(n int64,f func(io.Writer)error)*repStreamReader{return startRepStream(&storeRepSource{},f)}' >> "$p"
 else src="variants/$v.go";echo 'func lr20Start(n int64,f func(io.Writer)error)*repStreamReader{return startRepStreamSized(&storeRepSource{},f,n)}' >> "$p";fi
 if [[ $v = reuse* ]];then echo 'func lr20Release(r *repStreamReader,b []byte){r.releaseHTTPPiece(b)}' >> "$p"
 else echo 'func lr20Release(r *repStreamReader,b []byte){}' >> "$p";fi
 cp lab_test.go "variants/lab-$v/"
 cp go.mod "variants/lab-$v/"
 ln -sf "$(realpath "$src")" "variants/lab-$v/zeros3.go"
 (cd "variants/lab-$v"; "$go" test -c -o "../lab-$v.test")
 "variants/lab-$v.test" -test.run '^TestLR20' -test.v > "raw/lab-exact-$v.log"
done
for i in 1 2 3 4 5;do
 for v in $([[ $((i%2)) == 1 ]] && echo 'stock sized reuse reuse2' || echo 'reuse2 reuse sized stock');do
  "variants/lab-$v.test" -test.run '^$' -test.bench '^BenchmarkLR20(Output|Acknowledgment)$' -test.benchtime=38ms -test.benchmem -test.count=1 > "raw/lab-$v-$i.log"
 done
done
