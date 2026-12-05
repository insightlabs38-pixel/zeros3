#!/bin/bash
set -euo pipefail
repo=${1:?repo}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p full raw
git -C "$repo" archive "$pin" | tar -xf - -C full
cp code/{sketch_piece,native_proof}_test.go full/
python3 code/variants.py base/zeros3.go native stock reserve proof-main proof-probe proof
for m in stock reserve proof-main proof-probe proof; do
 cp "native/$m/zeros3.go" full/
 gofmt -w full/zeros3.go
 (cd full && GOMAXPROCS=3 go test -c -o "../native-$m.test")
 "./native-$m.test" -test.run '^TestMA47(ProofNative|WriteNativePieces)$' -test.timeout 5m -test.v >"raw/native-$m-exact.log"
 if [[ "$m" != stock ]]; then
  diff <(grep -o 'MA47\(PROOF\|WRITE\) .*' raw/native-stock-exact.log) <(grep -o 'MA47\(PROOF\|WRITE\) .*' "raw/native-$m-exact.log")
 fi
done
export GOMAXPROCS=1
for i in 1 2 3; do
 if [ $((i%2)) = 1 ]; then order='stock reserve proof-main proof-probe proof'; else order='proof proof-probe proof-main reserve stock'; fi
 for m in $order; do
  pat='^BenchmarkMA47Native(Write|Proof)$'
  if [[ "$m" == reserve ]]; then pat='^BenchmarkMA47NativeWrite$'; elif [[ "$m" != stock ]]; then pat='^BenchmarkMA47NativeProof$'; fi
  mkdir -p "raw/native/$m"
  taskset -c 0 "./native-$m.test" -test.run '^$' -test.bench "$pat" -test.benchtime=70ms -test.benchmem >"raw/native/$m/$i.log"
 done
done
