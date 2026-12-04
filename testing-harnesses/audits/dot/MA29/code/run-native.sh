#!/usr/bin/env bash
set -euo pipefail
engine=$(realpath "${1:?native DF33 root test tree}")
go=$(command -v "${GO:-go}")
export PATH="$(dirname "$go"):$PATH"
export GOMAXPROCS=4
mkdir -p variants raw
root=$(pwd)
sources() {
 python3 variants.py zeros3.go "variants/$1.go" "$2"
 "${go%/*}/gofmt" -w "variants/$1.go"
}
sources stream stream
sources final "${FLAGS:-index,owners,fifo,fifo-keep,rootcodec,rootbuf,stream}"
for v in stock stream final; do
 src="$root/variants/$v.go"
 [[ "$v" != stock ]] || src="$root/zeros3.go"
 python3 - "$engine" "$root" "$src" > "variants/overlay-$v.json" <<'PY'
import json,sys
e,r,s=sys.argv[1:]
print(json.dumps({'Replace':{
 e+'/zeros3.go':s, e+'/ma29_audit_test.go':r+'/ma29_test.go',
 e+'/ma29_root_test.go':r+'/root_test.go', e+'/ma29_native_test.go':r+'/native_test.go'
}}))
PY
 (cd "$engine"; "$go" test -overlay="$root/variants/overlay-$v.json" -c -o "$root/variants/native-$v.test")
done
for v in stock stream final; do
 variants/native-$v.test -test.run '^TestMA29(IndexAndRecipe|Owners|Graph|RootCodec|MixedStored)$' -test.v > "raw/native-exact-$v.log"
done
for i in 1 2 3 4 5; do
 for v in $([[ $((i%2)) == 1 ]] && echo 'stock stream final' || echo 'final stream stock'); do
  GOMAXPROCS=4 variants/native-$v.test -test.run '^$' -test.bench '^BenchmarkMA29(Native)?$/^(SQLite|CAR|Reconstruct|CacheReplace|Decode)$' -test.benchtime=70ms -test.benchmem -test.count=1 > "raw/native-$v-$i.log"
  GOMAXPROCS=4 variants/native-$v.test -test.run '^$' -test.bench '^BenchmarkMA29Native$/^(Merkle|TAR)$/^WarmWhole$' -test.benchtime=70ms -test.benchmem -test.count=1 >> "raw/native-$v-$i.log"
 done
done
