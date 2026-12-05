#!/bin/bash
set -euo pipefail
fixture=${1:?generated optimizer fixture};shift
ms=("$@"); if ((${#ms[@]}==0));then ms=(stock all);fi
for i in {1..3};do
 if ((i%2==0));then c=5;else c=2;fi
 for ((j=0;j<${#ms[@]};j++));do
   if ((i%2==0));then m=${ms[${#ms[@]}-1-j]};else m=${ms[j]};fi
   w=$(mktemp -d "$PWD/tmp/ma58-model.XXXXXXXX")
   cp -a "$fixture"/. "$w/"
   MA58_NATIVE_STORE="$w" GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkMA58(Build|Rank)$' -test.benchtime 170ms -test.benchmem >"raw/bench-$m-$i.txt"
   rm -rf -- "$w"
 done
done
