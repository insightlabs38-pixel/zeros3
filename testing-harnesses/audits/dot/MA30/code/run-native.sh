#!/usr/bin/env bash
set -euo pipefail
go=$(command -v "${GO:-go}")
export PATH="$(dirname "$go"):$PATH" GOMAXPROCS=4
root=$(pwd)
native=$(realpath "${1:?native DF33 root project}")
export MA30_TAR="${2:?LR19 native wide TAR fixture}" MA30_FIXTURES="${MA30_FIXTURES:-$root/native-fixtures}" MA30_SQLITE="${MA30_SQLITE:-$root/field.db}"
mkdir -p raw variants
[[ -f "$MA30_SQLITE" ]] || python3 fixture.py "$MA30_SQLITE" > raw/sqlite-fixture.log
primary=rangebuf,onehint,hitlen,cache-account,sql-page,sql-node,sql-small,car-late-index,car-slice,car-geometry,car-sparse,car-header
for v in stock initial without-nav borrow; do
 src="$root/zeros3.go"
 if [[ $v = initial ]]; then
  python3 variants.py zeros3.go variants/initial.go "$primary";src="$root/variants/initial.go"
 elif [[ $v = borrow ]]; then
  python3 variants.py zeros3.go variants/borrow.go "$primary,borrow-last";src="$root/variants/borrow.go"
 elif [[ $v = without-nav ]]; then
  python3 variants.py zeros3.go variants/without-nav.go "${primary%,car-sparse,car-header}";src="$root/variants/without-nav.go"
 fi
 [[ $v = stock ]] || "${go%/*}/gofmt" -w "$src"
 python3 - "$native" "$root" "$src" <<'PY' > "variants/$v.json"
import json,sys
n,r,s=sys.argv[1:]
print(json.dumps({'Replace':{n+'/zeros3.go':s,n+'/ma30_native_test.go':r+'/native_test.go',n+'/ma30_tar_fixture_test.go':r+'/tar_fixture_test.go'}}))
PY
 (cd "$native"; "$go" test -overlay="$root/variants/$v.json" -c -o "$root/variants/$v.test")
done
if [[ ! -d "$MA30_FIXTURES" ]]; then
 MA30_MAKE=yes variants/stock.test -test.run '^TestMA30MakeFixtures$' -test.v > raw/fixture.log
fi
for v in stock initial without-nav borrow; do
 variants/$v.test -test.run '^TestMA30ExactNative$' -test.v > "raw/exact-$v.log"
 if [[ $v = stock ]]; then
  set +e
  variants/$v.test -test.run '^TestMA30VerifiedCacheLength$' -test.v > raw/stock-hitlen-correctness.log
  rc=$?
  set -e
  printf 'exit=%s\n' "$rc" >> raw/stock-hitlen-correctness.log
 else
  variants/$v.test -test.run '^TestMA30VerifiedCacheLength$' -test.v > "raw/$v-hitlen-correctness.log"
  diff -u <(grep 'MA30BYTES ' raw/exact-stock.log) <(grep 'MA30BYTES ' "raw/exact-$v.log")
 fi
done
for i in 1 2 3 4 5; do
 for v in $([[ $((i%2)) == 1 ]] && echo 'stock initial without-nav borrow' || echo 'borrow without-nav initial stock'); do
  variants/$v.test -test.run '^$' -test.bench '^BenchmarkMA30Native$' -test.benchtime=65ms -test.benchmem -test.count=1 > "raw/native-$v-$i.log"
 done
done
