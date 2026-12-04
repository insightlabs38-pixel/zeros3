#!/usr/bin/env bash
set -euo pipefail
go=$(command -v "${GO:-go}")
export PATH="$(dirname "$go"):$PATH" GOMAXPROCS=4
root=$PWD
native=$(realpath "$1")
action=$2;shift 2
mkdir -p variants raw patches
if [[ $action = compile ]];then
 for v in "$@";do
  src="$root/zeros3.go"
  if [[ $v != stock ]];then
   flags=$v
   [[ $v != selected ]] || flags=${MA32_SELECTION:?selected feature list}
   src="$root/variants/$v.go"
   python3 code/variants.py zeros3.go "$flags" > "$src"
   gofmt -w "$src"
   diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" > "patches/$v.patch" || [[ $? == 1 ]]
   path=$(mktemp -d "$root/variants/verify.XXXX")
   cp zeros3.go "$path/zeros3.go"
   (cd "$path";git apply --check "$root/patches/$v.patch";git apply "$root/patches/$v.patch")
   cmp "$path/zeros3.go" "$src";rm "$path/zeros3.go";rmdir "$path"
  fi
  python3 - "$native" "$root" "$src" <<'PY' > "variants/$v.json"
import json,sys
n,r,s=sys.argv[1:]
print(json.dumps(dict(Replace={n+'/zeros3.go':s,n+'/ma32_test.go':r+'/code/ma32_test.go',n+'/ma32_queue_test.go':r+'/code/queue_test.go'})))
PY
  (cd "$native";"$go" test -overlay="$root/variants/$v.json" -c -o "$root/variants/$v.test") > "raw/compile-$v.log" 2>&1
 done
elif [[ $action = exact ]];then
 for v in "$@";do
  "variants/$v.test" -test.run '^TestMA32(ProbeAndDormantTransition|NativeRangeAndClosure)$' -test.v > "raw/exact-$v.log" 2>&1
  [[ $v = stock ]] || diff -u <(sed -n 's/^.*MA32EXACT /MA32EXACT /p' raw/exact-stock.log) <(sed -n 's/^.*MA32EXACT /MA32EXACT /p' "raw/exact-$v.log")
 done
elif [[ $action = pairs ]];then
 v=$1; regex=$2; label=${3:-$v}; dur=${4:-75ms}
 for i in 1 2 3 4 5;do
  for t in $([[ $((i%2)) == 1 ]] && echo "stock $v" || echo "$v stock");do
   "variants/$t.test" -test.run '^$' -test.bench "$regex" -test.benchtime="$dur" -test.benchmem -test.count=1 > "raw/pair-$label-$t-$i.log"
  done
 done
else
 echo "unknown action $action";exit 2
fi
