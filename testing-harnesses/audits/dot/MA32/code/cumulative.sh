#!/usr/bin/env bash
set -euo pipefail
g=$(command -v "${GO:-go}")
export PATH="$(dirname "$g"):$PATH" GOMAXPROCS=4
r=$PWD; n=$(realpath "$1"); lr20=$(realpath "$2")
mkdir -p variants/lr20-work
cp zeros3.go variants/lr20-work/zeros3.go
(cd variants/lr20-work; git apply --check "$lr20";git apply "$lr20")
cp variants/lr20-work/zeros3.go variants/lr20.go
python3 code/variants.py variants/lr20.go ranges > variants/lr20ranges.go
gofmt -w variants/lr20ranges.go
diff -u --label a/zeros3.go --label b/zeros3.go variants/lr20.go variants/lr20ranges.go > patches/ranges-after-lr20.patch || [[ $? == 1 ]]
(cd variants/lr20-work;git apply --check "$r/patches/ranges-after-lr20.patch";git apply "$r/patches/ranges-after-lr20.patch")
cmp variants/lr20-work/zeros3.go variants/lr20ranges.go
for v in lr20 lr20ranges;do
 python3 - "$n" "$r" "$v" <<'PY' > "variants/$v.json"
import json,sys
n,r,v=sys.argv[1:]
print(json.dumps(dict(Replace={n+'/zeros3.go':r+'/variants/'+v+'.go',n+'/ma32_test.go':r+'/code/ma32_test.go'})))
PY
 (cd "$n";"$g" test -overlay="$r/variants/$v.json" -c -o "$r/variants/$v.test")
 "variants/$v.test" -test.run '^TestMA32NativeRangeAndClosure$' -test.v > "raw/exact-$v.log"
done
diff -u <(grep MA32EXACT raw/exact-lr20.log) <(grep MA32EXACT raw/exact-lr20ranges.log)
for i in 1 2 3 4 5;do
 for t in $([[ $((i%2)) == 1 ]] && echo 'lr20 lr20ranges' || echo 'lr20ranges lr20');do
  "variants/$t.test" -test.run '^$' -test.bench '^BenchmarkMA32NativeRanges$' -test.benchtime=100ms -test.benchmem -test.count=1 > "raw/pair-cumulative-$t-$i.log"
 done
done
python3 code/summarize.py cumulative lr20 > raw/metrics-cumulative.tsv
sha256sum variants/lr20.go variants/lr20ranges.go patches/ranges-after-lr20.patch > raw/cumulative-digests.txt
