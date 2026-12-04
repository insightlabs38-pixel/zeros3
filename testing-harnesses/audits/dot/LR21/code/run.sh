#!/usr/bin/env bash
set -euo pipefail
g=$(command -v "${GO:-go}")
export PATH="$(dirname "$g"):$PATH" GOMAXPROCS=4 LR21_FIXTURES="$PWD/fixtures"
root=$PWD
native=$(realpath "$1")
action=$2; shift 2
mkdir -p variants raw patches
if [[ $action = compile ]]; then
 for v in "$@"; do
  src="$root/zeros3.go"
  if [[ $v != stock ]];then
   src="$root/variants/$v.go"
   python3 code/variant.py zeros3.go "$v" > "$src"
   gofmt -w "$src"
   diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" > "patches/$v.patch" || [[ $? == 1 ]]
   p=$(mktemp -d "$root/variants/verify.XXXXXX")
   cp zeros3.go "$p/zeros3.go"
   (cd "$p"; git apply --check "$root/patches/$v.patch"; git apply "$root/patches/$v.patch")
   cmp "$p/zeros3.go" "$src"; rm "$p/zeros3.go"; rmdir "$p"
  fi
  python3 - "$src" "variants/instrument-$v.go" <<'PY'
import sys
from pathlib import Path
p,out=sys.argv[1:]
s=Path(p).read_text()
at='if len(chain) > merkleMaxSections {'
assert s.count(at)==1
Path(out).write_text(s.replace(at,at+'\n\t\tlr21RolloverEvents.Add(1)',1))
PY
  python3 - "$root" "$native" "$v" <<'PY' > "variants/$v.json"
import json,sys
r,n,v=sys.argv[1:]
print(json.dumps(dict(Replace={n+'/zeros3.go':r+'/variants/instrument-'+v+'.go',n+'/lr21_test.go':r+'/code/lr21_test.go'})))
PY
  (cd "$native"; "$g" test -overlay "$root/variants/$v.json" -c -o "$root/variants/$v.test")
 done
elif [[ $action = sample ]]; then
 split=$1; layout=$2; prune=$3; label=$4; shift 4
 export LR21_CORPUS="$split" LR21_LAYOUT="$layout" LR21_PRUNE="$prune"
 for v in "$@";do
  "variants/$v.test" -test.run '^TestLR21Native$' -test.v -test.timeout=5m > "raw/$label-$v.log" 2>&1
 done
else
 echo "unknown action $action"; exit 2
fi
