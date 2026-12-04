#!/usr/bin/env bash
set -euo pipefail
go=$(command -v "${GO:-go}")
export PATH="$(dirname "$go"):$PATH" GOMAXPROCS=4 MA31_FIXTURES="$PWD/fixtures"
root=$PWD
native=$(realpath "$1")
for v in stock aheadio preorder; do
 src="$root/zeros3.go"
 if [[ $v != stock ]]; then
  src="$root/variants/$v.go"
  if [[ ! -f $src ]]; then
   python3 code/variants.py zeros3.go "$v" > "$src"
   gofmt -w "$src"
   diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" > "patches/$v.patch" || [[ $? == 1 ]]
   temp=$(mktemp -d "$root/variants/check-aheadio.XXXXXX")
   cp zeros3.go "$temp/zeros3.go"
   (cd "$temp"; git apply --check "$root/patches/$v.patch"; git apply "$root/patches/$v.patch")
   cmp "$temp/zeros3.go" "$src"
   rm "$temp/zeros3.go"; rmdir "$temp"
  fi
 fi
 python3 - "$native" "$root" "$src" <<'PY' > "variants/isolate-$v.json"
import json,sys
n,r,s=sys.argv[1:]
print(json.dumps(dict(Replace={n+'/zeros3.go':s,n+'/ma31_test.go':r+'/code/ma31_test.go',n+'/ma31_manifest_test.go':r+'/code/ma31_manifest_test.go'})))
PY
 (cd "$native"; "$go" test -overlay "$root/variants/isolate-$v.json" -c -o "$root/variants/isolate-$v.test") > "raw/compile-isolate-$v.log" 2>&1
 "variants/isolate-$v.test" -test.run '^TestMA31(PhysicalManifest|StoredSharedGraph)$' -test.v > "raw/native-exact-$v.log"
 [[ $v = stock ]] || diff -u <(sed -E -n 's/^.*MA31PHYSICAL (.*) total_calls=.*/\1/p' raw/native-exact-stock.log) <(sed -E -n 's/^.*MA31PHYSICAL (.*) total_calls=.*/\1/p' "raw/native-exact-$v.log")
done
for v in aheadio preorder; do
 for i in 1 2 3 4 5; do
  for t in $([[ $((i%2)) == 1 ]] && echo "stock $v" || echo "$v stock"); do
   "variants/isolate-$t.test" -test.run '^$' -test.bench '^BenchmarkMA31Manifest(Scan|Build)$' -test.benchtime=100ms -test.benchmem -test.count=1 > "raw/pair-native-$v-$t-$i.log"
  done
 done
 python3 code/summarize.py "native-$v" > "raw/metrics-native-$v.tsv"
done
