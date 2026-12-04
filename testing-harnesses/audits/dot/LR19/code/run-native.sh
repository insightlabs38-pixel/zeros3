#!/usr/bin/env bash
set -euo pipefail
go=$(command -v "${GO:-go}")
export PATH="$(dirname "$go"):$PATH"
export GOMAXPROCS=4
root=$(pwd)
native=$(realpath "${1:?DF33 root package}")
export LR19_FIXTURES="${LR19_FIXTURES:-$root/native-fixtures}"
mkdir -p raw
python3 native.py zeros3.go candidate.go
python3 native.py zeros3.go nonmemo.go nonmemo
"${go%/*}/gofmt" -w candidate.go nonmemo.go
for v in stock candidate nonmemo; do
 src="$root/$v.go"; [[ $v != stock ]] || src="$root/zeros3.go"
 python3 - "$native" "$root" "$src" <<'PY' > "$v.json"
import json,sys
n,r,s=sys.argv[1:]
print(json.dumps({'Replace':{n+'/zeros3.go':s,n+'/lr19_native_test.go':r+'/native_test.go'}}))
PY
 (cd "$native"; "$go" test -overlay="$root/$v.json" -c -o "$root/$v.native")
done
if [[ ! -d "$LR19_FIXTURES" ]]; then
 LR19_MAKE=yes ./stock.native -test.v -test.run '^TestLR19MakeFixtures$' >raw/fixture.log
fi
for v in stock candidate nonmemo; do
 expected=no; [[ $v = stock ]] || expected=yes
 LR19_EXPECT_COMPACT="$expected" ./"$v.native" -test.run '^TestLR19NativeExact$' -test.v > "raw/native-exact-$v.log"
done
for v in candidate nonmemo; do
 diff -u <(grep 'LR19NATIVE ' raw/native-exact-stock.log) <(grep 'LR19NATIVE ' "raw/native-exact-$v.log")
done
for i in 1 2 3 4 5; do
 for v in $([[ $((i%2)) == 1 ]] && echo 'stock candidate nonmemo' || echo 'nonmemo candidate stock');do
  ./"$v.native" -test.run '^$' -test.bench '^BenchmarkLR19Native$' -test.benchtime=120ms -test.benchmem -test.count=1 > "raw/native-$v-$i.log"
 done
done
