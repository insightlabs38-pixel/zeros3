#!/usr/bin/env bash
set -euo pipefail
src=$1;small=$2;actual=$3
for i in {1..3};do
 if ((i%2));then modes='native-stock native-patch';c=2;else modes='native-patch native-stock';c=5;fi
 for f in small-8192 text-wide group-true;do
  case "$f" in small-8192)dir=$small;;group-true)dir=$actual;;*)dir=$src;;esac
  for m in $modes;do
   MA60_NATIVE_FIXTURES="$dir" MA60_FAMILY="$f" GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.v -test.timeout=5m \
      -test.run '^TestMA60NativePartTiming$' >"raw/native-$f-$m-$i.txt"
  done
 done
done
