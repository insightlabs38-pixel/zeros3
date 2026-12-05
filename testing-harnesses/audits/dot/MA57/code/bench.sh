#!/bin/bash
set -euo pipefail
fixture=${1:?prepared native store}
axis=${2:-bench}
for i in {1..3};do
 if ((i%2==0));then c=5;ms=(whole probe epoch seenmap stack edges shadow dirty all stock);else c=2;ms=(stock all dirty shadow edges stack seenmap epoch probe whole);fi
 for m in "${ms[@]}";do
  case "$m" in
   stock|all) what='(Build|Invalidate|Read|Native)';;
   dirty|shadow|edges) what=Build;;
   stack|seenmap|epoch) what=Invalidate;;
   probe|whole) what=Read;;
  esac
  if [ "$m" = stock ] || [ "$m" = all ];then
   w=$(mktemp -d "$PWD/tmp/ma57-native.XXXXXXXX"); cp -a "$fixture"/. "$w/"
  else
   w=""
  fi
  MA57_NATIVE_STORE="$w" GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench "^BenchmarkMA57$what\$" -test.benchtime 160ms -test.benchmem >"raw/$axis-$m-$i.txt" 2>&1
  if [ -n "$w" ];then rm -rf -- "$w";fi
 done
done
python3 code/pairs.py "$axis" >"raw/$axis-pairs.tsv"
