#!/bin/bash
set -euo pipefail
for i in 1 2 3;do
 case "$i" in 
  1)c=2;a=(stock combined typed record);b=(stock combined);;
  2)c=5;a=(record typed combined stock);b=(combined stock);;
  3)c=2;a=(typed stock record combined);b=(stock combined);;
 esac
 for m in "${a[@]}";do
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkMA51Plan$' -test.benchtime 80ms -test.benchmem >"raw/cost-$m-$i.txt"
 done
 for m in "${b[@]}";do
  GOMAXPROCS=1 ZEROS3_CAS_BATCH_MIB=1 taskset -c "$c" "tmp/native-$m.test" -test.run '^$' -test.bench '^BenchmarkMA51NativeImport$' -test.benchmem -test.benchtime 2x >"raw/import-$m-$i.txt"
 done
done
