#!/usr/bin/env bash
set -euo pipefail
g=$(command -v "${GO:-go}")
export PATH="$(dirname "$g"):$PATH" GOMAXPROCS=4 MA32_DORMANT="$PWD/fixtures/dormant"
root=$PWD; n=$(realpath "$1")
mkdir -p fixtures
for v in stock noroot probe;do
 python3 - "$root" "$n" "$v" <<'PY' > "variants/extended-$v.json"
import json,sys
r,n,v=sys.argv[1:]
d=json.load(open(r+'/variants/'+v+'.json'))
d['Replace'][n+'/ma32_store_case_test.go']=r+'/code/store_case_test.go'
print(json.dumps(d))
PY
 (cd "$n";"$g" test -overlay="$root/variants/extended-$v.json" -c -o "$root/variants/extended-$v.test")
done
"variants/extended-stock.test" -test.run '^TestMA32CreateDormantStore$' -test.v > raw/dormant-fixture.log
for v in stock probe;do "variants/extended-$v.test" -test.run '^TestMA32SupportedProbeParity$' -test.v > "raw/extended-exact-$v.log";done
diff -u <(grep MA32EXACT raw/extended-exact-stock.log) <(grep MA32EXACT raw/extended-exact-probe.log)
for i in 1 2 3 4 5;do
 for t in $([[ $((i%2)) == 1 ]] && echo 'stock noroot' || echo 'noroot stock');do
  "variants/extended-$t.test" -test.run '^$' -test.bench '^BenchmarkMA32DormantStore$' -test.benchtime=100ms -test.benchmem -test.count=1 > "raw/pair-extended-$t-$i.log"
 done
done
python3 code/summarize.py extended > raw/metrics-extended.tsv
