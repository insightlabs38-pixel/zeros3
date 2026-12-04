#!/usr/bin/env bash
set -euo pipefail
go=$(command -v "${GO:-go}")
export PATH="$(dirname "$go"):$PATH" GOMAXPROCS=4
root=$(pwd)
native=$(realpath "${1:?DF33 native root test package}")
export LR19_FIXTURES="${LR19_FIXTURES:-$root/native-fixtures}"
python3 - <<'PY'
from pathlib import Path
s=Path('candidate.go').read_text()
old='if requestOnly && nd >= 128 {'
assert s.count(old)==1
s=s.replace(old,'if requestOnly && nd >= 128 && !lr19ForceMap {')
needle='func unmarshalRepRootView('
i=s.index('// When requestOnly is true')
assert needle in s[i:i+500]
s=s[:i]+'var lr19ForceMap = os.Getenv("LR19_FORCE_MAP") == "1"\n\n'+s[i:]
Path('bridge.go').write_text(s)
PY
"${go%/*}/gofmt" -w bridge.go
python3 - "$native" "$root" <<'PY' > bridge.json
import json,sys
n,r=sys.argv[1:]
print(json.dumps({'Replace':{n+'/zeros3.go':r+'/bridge.go',n+'/lr19_native_test.go':r+'/native_test.go',n+'/lr19_bridge_test.go':r+'/bridge_test.go'}}))
PY
(cd "$native"; "$go" test -overlay="$root/bridge.json" -c -o "$root/bridge.native")
mkdir -p raw
for i in 1 2 3 4 5;do
 for v in $([[ $((i%2)) == 1 ]] && echo 'map view' || echo 'view map'); do
  export LR19_FORCE_MAP=0 LR19_EXPECT_COMPACT=yes
  [[ $v != map ]] || export LR19_FORCE_MAP=1 LR19_EXPECT_COMPACT=no
  ./bridge.native -test.run '^TestLR19NativeRetained$' -test.v > "raw/bridge-live-$v-$i.log"
  ./bridge.native -test.run '^$' -test.bench '^BenchmarkLR19Native$/^wide$/^(Cold4K|Warm4K|Warm64K|WarmWhole)$' -test.benchtime=160ms -test.benchmem -test.count=1 > "raw/bridge-$v-$i.log"
 done
done
for v in map view;do
 export LR19_FORCE_MAP=0 LR19_EXPECT_COMPACT=yes
 [[ $v != map ]] || export LR19_FORCE_MAP=1 LR19_EXPECT_COMPACT=no
 ./bridge.native -test.run '^TestLR19NativeExact$' -test.v > "raw/bridge-exact-$v.log"
done
diff -u <(grep 'LR19NATIVE ' raw/bridge-exact-map.log) <(grep 'LR19NATIVE ' raw/bridge-exact-view.log)
