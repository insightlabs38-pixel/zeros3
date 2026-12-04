#!/usr/bin/env bash
set -euo pipefail
root=$(pwd)
native=$(realpath "${1:?tested DF37 Go checkout}")
mode=${2:?compile, exact, stock, screen, or pairs}
shift 2
go=$(command -v "${GO:-go}")
export PATH="$(dirname "$go"):$PATH" GOMAXPROCS=4 MA31_FIXTURES="$root/fixtures"
mkdir -p variants raw patches
if [[ $mode == compile ]]; then
 for v in "$@"; do
  src="$root/zeros3.go"
  if [[ $v != stock ]]; then
   src="$root/variants/$v.go"
   features=$v
   if [[ $v = selected ]]; then features=${MA31_SELECTION:?exact selected feature list}; fi
   python3 code/variants.py zeros3.go "$features" > "$src"
   gofmt -w "$src"
   diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" > "patches/$v.patch" || [[ $? == 1 ]]
   clean=$(mktemp -d "$root/variants/recheck.XXXXXX")
   cp zeros3.go "$clean/zeros3.go"
   (cd "$clean"; git apply --check "$root/patches/$v.patch"; git apply "$root/patches/$v.patch")
   cmp "$clean/zeros3.go" "$src"
   rm "$clean/zeros3.go"; rmdir "$clean"
  fi
  python3 - "$native" "$src" "$root/code/ma31_test.go" <<'PY' > "variants/$v.json"
import json,sys
n,s,t=sys.argv[1:]
print(json.dumps(dict(Replace={n+'/zeros3.go':s,n+'/ma31_test.go':t})))
PY
  (cd "$native"; "$go" test -overlay="$root/variants/$v.json" -c -o "$root/variants/$v.test") > "raw/compile-$v.log" 2>&1
 done
elif [[ $mode == exact ]]; then
 for v in "$@"; do
  "variants/$v.test" -test.run '^TestMA31' -test.v > "raw/exact-$v.log" 2>&1
  if [[ $v != stock ]]; then
   diff -u <(sed -n 's/^.*MA31EXACT /MA31EXACT /p' raw/exact-stock.log) <(sed -n 's/^.*MA31EXACT /MA31EXACT /p' "raw/exact-$v.log")
  fi
 done
elif [[ $mode == stock ]]; then
 "variants/stock.test" -test.run '^$' -test.bench '^BenchmarkMA31' -test.benchmem -test.benchtime=45ms -test.count=1 > raw/stock-all.log
elif [[ $mode == screen ]]; then
 for v in "$@"; do
  case $v in
   scan|scandirect|preorder|ahead) regex='^BenchmarkMA31Merkle$/^(treeSHA1|treeSHA3|smallSHA3|wideSHA3)$/^(ScanMem|ScanFile|BuildProof)$';;
   scratch) regex='^BenchmarkMA31Merkle$/^(treeSHA1|treeSHA3|smallSHA3)$/^BuildProof$';;
   dec|walk|fixed) regex='^BenchmarkMA31Merkle$/^(treeSHA1|treeSHA3|smallSHA3)$/^(Reconstruct|Reach|BuildProof)$';;
   elf) regex='^BenchmarkMA31ELF$';;
   tarhash) regex='^BenchmarkMA31Containers$/^Tar$';;
   zsunit) regex='^BenchmarkMA31Containers$/^(source.zst|engine.zst)$';;
   *) echo "unknown $v"; exit 2;;
  esac
  for i in 1 2 3 4 5; do
   for test in $([[ $((i%2)) == 1 ]] && echo "stock $v" || echo "$v stock"); do
    "variants/$test.test" -test.run '^$' -test.bench "$regex" -test.benchmem -test.benchtime=65ms -test.count=1 > "raw/pair-$v-$test-$i.log"
   done
  done
 done
elif [[ $mode == pairs ]]; then
 v=$1; regex=$2; label=${3:-$v}
 for i in 1 2 3 4 5; do
  for test in $([[ $((i%2)) == 1 ]] && echo "stock $v" || echo "$v stock"); do
   "variants/$test.test" -test.run '^$' -test.bench "$regex" -test.benchmem -test.benchtime=110ms -test.count=1 > "raw/pair-$label-$test-$i.log"
  done
 done
else
 echo "unknown $mode"; exit 2
fi
