#!/bin/bash
set -euo pipefail
for i in 1 2 3 4 5;do
 case "$i" in 
  1)c=5;ms=(stock unroll paged);;
  2)c=2;ms=(paged stock unroll);;
  3)c=5;ms=(unroll paged stock);;
  4)c=2;ms=(unroll stock paged);;
  5)c=5;ms=(paged unroll stock);;
 esac
 for m in "${ms[@]}";do
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkLR35Build$/^(N65536|N524288|N4194304)$/^(random|repeated|nginx|lua)$' -test.benchmem -test.benchtime 140ms >"raw/recheck-$m-$i.txt"
 done
 for m in "${ms[@]}";do
  if [ "$m" = paged ];then continue;fi
  q=$(mktemp -d "$PWD/tmp/native-pair.XXXXXXXX")
  cp -a "$LR35_WIDE/group-true" "$q/"
  GOMAXPROCS=1 LR34_NATIVE_FIXTURE="$q" taskset -c "$c" "tmp/native-$m.test" -test.run '^$' -test.bench '^Benchmark(LR35ColdBest|LR34NativeRebase)$' -test.benchmem -test.benchtime 4x >"raw/nativebench-$m-$i.txt"
  rm -rf -- "$q"
 done
done
