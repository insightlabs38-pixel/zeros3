#!/bin/bash
set -euo pipefail
repo=${1:?repo};fixture=${2:?fixture}
for m in history ordinal outside external blob rank top;do
 if [[ -x "tmp/$m.test" && -s "raw/native-$m.receipt" ]] && cmp -s raw/native-stock.receipt "raw/native-$m.receipt";then continue;fi
 bash code/native.sh "$repo" "$m"
done
for i in {1..3};do
 if ((i%2==0));then c=5;ms=(top rank blob external outside ordinal history stock);else c=2;ms=(stock history ordinal outside external blob rank top);fi
 for m in "${ms[@]}";do
  case "$m" in
   stock) what='(Build|Rank)';;
   rank|top) what=Rank;;
   *) what=Build;;
  esac
  if grep -q "^PASS$" "raw/independent-$m-$i.txt" 2>/dev/null;then continue;fi
  w=$(mktemp -d "$PWD/tmp/native-graph.XXXXXXXX")
  if [ "$what" != Rank ];then cp -a "$fixture"/. "$w/";fi
  MA58_NATIVE_STORE="$w" GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench "^BenchmarkMA58$what\$" -test.benchtime 180ms -test.benchmem >"raw/independent-$m-$i.txt"
  rm -rf -- "$w"
 done
done
python3 code/pairs.py independent >raw/independent-pairs.tsv
