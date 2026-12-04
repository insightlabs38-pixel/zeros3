#!/usr/bin/env bash
set -euo pipefail
go=$(command -v "${GO:-go}")
export PATH="$(dirname "$go"):$PATH" GOMAXPROCS=4
root=$(pwd)
native=$(realpath "${1:?DF33 native tests}")
ma30=$(realpath "${2:?MA30 native fixture workdir}")
export MA30_FIXTURES="$ma30/native-fixtures" MA30_SQLITE="$ma30/field.db" MA30_TAR="${3:?LR19 native TAR/wide}"
mkdir -p raw variants
for v in stock sized reuse;do
 src="$root/zeros3.go"; [[ $v = stock ]] || src="$root/variants/$v.go"
 python3 - "$native" "$root" "$ma30" "$src" <<'PY' > "variants/native-$v.json"
import json,sys
n,r,m,s=sys.argv[1:]
paths={'zeros3.go':s,'lr20_native_test.go':r+'/native_test.go','lr20_signer_test.go':r+'/signer_test.go','ma30_native_test.go':m+'/native_test.go','ma30_tar_fixture_test.go':m+'/tar_fixture_test.go'}
print(json.dumps({'Replace':{n+'/'+x:y for x,y in paths.items()}}))
PY
 (cd "$native"; "$go" test -overlay="$root/variants/native-$v.json" -c -o "$root/variants/native-$v.test")
 "variants/native-$v.test" -test.run '^TestLR20Native(Signed|EarlyClose)$' -test.v > "raw/native-exact-$v.log"
 [[ $v = stock ]] || diff -u <(grep 'LR20SIGNED ' raw/native-exact-stock.log) <(grep 'LR20SIGNED ' "raw/native-exact-$v.log")
done
for i in 1 2 3 4 5;do
 for v in $([[ $((i%2)) == 1 ]] && echo 'stock sized reuse' || echo 'reuse sized stock');do
  "variants/native-$v.test" -test.run '^$' -test.bench '^BenchmarkLR20Native$' -test.benchtime=55ms -test.benchmem -test.count=1 > "raw/native-$v-$i.log"
 done
done
