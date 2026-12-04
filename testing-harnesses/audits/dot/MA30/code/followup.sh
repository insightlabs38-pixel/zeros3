#!/usr/bin/env bash
set -euo pipefail
go=$(command -v "${GO:-go}")
export PATH="$(dirname "$go"):$PATH" GOMAXPROCS=4
root=$(pwd); native=$(realpath "${1:?DF33 test tree}")
export MA30_TAR="${2:?LR19 native wide TAR}" MA30_FIXTURES="${MA30_FIXTURES:-$root/native-fixtures}" MA30_SQLITE="${MA30_SQLITE:-$root/field.db}"
for spec in sqlite-only:sql-page,sql-node,sql-small selective:rangebuf,onehint,hitlen,cache-account,sql-page,sql-node,sql-small,car-late-index,car-slice,car-geometry,car-sparse,car-eager,borrow-last,borrow-virtual;do
 v=${spec%%:*}; p="$root/variants/$v.go"
 python3 variants.py zeros3.go "$p" "${spec#*:}"
 "${go%/*}/gofmt" -w "$p"
 python3 - "$native" "$root" "$p" <<'PY' > "variants/follow-$v.json"
import json,sys
n,r,s=sys.argv[1:]
paths={'zeros3.go':s,'ma30_native_test.go':r+'/native_test.go','ma30_tar_fixture_test.go':r+'/tar_fixture_test.go','ma30_extra_native_test.go':r+'/extra_native_test.go','ma30_virtual_test.go':r+'/virtual_test.go'}
print(json.dumps({'Replace':{n+'/'+x:y for x,y in paths.items()}}))
PY
 (cd "$native"; "$go" test -overlay="$root/variants/follow-$v.json" -c -o "$root/variants/$v.test")
done
variants/selective.test -test.run '^TestMA30(NativeBoundaries|VirtualBorrowAcrossReaderReuse|ExactNative|VerifiedCacheLength|PrefetchAccounting|SignedRanges)$' -test.v > raw/follow-exact.log
diff -u <(grep 'MA30BYTES ' raw/exact-stock.log) <(grep 'MA30BYTES ' raw/follow-exact.log)
for i in 1 2 3 4 5;do
 for v in $([[ $((i%2)) == 1 ]] && echo 'stock initial borrow selective sqlite-only' || echo 'sqlite-only selective borrow initial stock');do
  filter='^BenchmarkMA30Native$/^(SQLiteShape|SQLiteField|CARv1|CARv2|TAR)$/^(Cold4K|Warm4K|WarmWhole)$'
  if [[ $v = sqlite-only ]];then filter='^BenchmarkMA30Native$/^(SQLiteShape|SQLiteField)$/^WarmWhole$';fi
  variants/$v.test -test.run '^$' -test.bench "$filter" -test.benchtime=90ms -test.benchmem -test.count=1 > "raw/follow-$v-$i.log"
 done
done
(cd "$native"; "$go" test -overlay="$root/variants/follow-selective.json" -race -v -count=1 -run '^(TestMA30(VerifiedCacheLength|NativeBoundaries|VirtualBorrowAcrossReaderReuse|PackedBorrowLifetime|PrefetchAccounting|SignedRanges)|TestRep(ConcurrentReadsMixedTiers|ConcurrentPutsAndReads))$' . > "$root/raw/selective-race.log" 2>&1)
"$go" build -o variants/selective-standalone variants/selective.go
sha256sum variants/selective{.go,.test,-standalone} > raw/selective-digests.tsv
