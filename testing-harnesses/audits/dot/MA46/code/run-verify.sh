#!/bin/bash
set -euo pipefail
python3 code/variants.py base/zeros3.go deeper stock verify-buf
cp code/{native_reach,verify_buf}_test.go full/
printf 'package main\nvar ma46BenchSink int\n' >full/ma46_sink_test.go
for m in stock verify-buf; do
 cp "deeper/$m/zeros3.go" full/
 gofmt -w full/zeros3.go
 (cd full && GOMAXPROCS=3 go test -c -o "../$m-verify.test")
 "./$m-verify.test" -test.run '^TestMA46VerifyBufferNative$' -test.timeout 3m -test.v >"raw/$m-verify-exact.log"
done
diff <(grep MA46VERIFY raw/stock-verify-exact.log) <(grep MA46VERIFY raw/verify-buf-verify-exact.log)
export GOMAXPROCS=1
for i in 1 2 3; do
 if [ $((i%2)) = 1 ]; then order='stock verify-buf'; else order='verify-buf stock'; fi
 for m in $order; do
  mkdir -p "raw/verify/$m"
  taskset -c 0 "./$m-verify.test" -test.run '^$' -test.bench '^BenchmarkMA46VerifyBuffer$' -test.benchmem -test.benchtime=90ms >"raw/verify/$m/$i.log"
 done
done
