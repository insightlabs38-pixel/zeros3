#!/bin/bash
set -euo pipefail
repo=${1:?repo}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p full
git -C "$repo" archive "$pin" go.mod $(git -C "$repo" ls-tree --name-only "$pin"|grep '_test.go$')|tar -xf - -C full
cp code/native_test.go full/ma52_native_test.go
for m in stock stream combined;do
 cp "variants/$m/zeros3.go" full/
 (cd full;go test -c -o "../tmp/native-$m.test")
done
for i in 1 2 3;do
 case "$i" in 1)c=2;modes=(stock stream combined);;2)c=5;modes=(combined stock stream);;3)c=2;modes=(stream combined stock);;esac
 for m in "${modes[@]}";do
  GOMAXPROCS=1 ZEROS3_CAS_BATCH_MIB=1 taskset -c "$c" "tmp/native-$m.test" -test.v -test.count=1 -test.timeout 5m -test.run '^TestMA52NativePeerRecovery$' >"raw/native-$m-$i.txt" 2>&1
  grep -oE 'MA52(DISCOVERY|STREAM) .*' "raw/native-$m-$i.txt" >"raw/native-$m-$i.receipt"
 done
done
for i in 1 2 3;do
 for m in stock stream combined;do cmp raw/native-stock-1.receipt "raw/native-$m-$i.receipt";done
done
