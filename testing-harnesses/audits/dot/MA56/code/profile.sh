#!/bin/bash
set -euo pipefail
for m in stock selected;do
 for c in Native Save;do
  w=$(mktemp -d "$PWD/tmp/ma56-warm.XXXXXXXX")
  cp -a tmp/fixtures/. "$w/"
  b='^BenchmarkMA56Native$'
  if [ "$c" = Save ];then b='^BenchmarkMA56Save$/^131169$/^sparse$';fi
  p="tmp/prof-$m-$c"
  MA56_STORE="$w" GOMAXPROCS=1 taskset -c 5 "tmp/$m.test" -test.run '^$' -test.bench "$b" -test.benchtime 1s -test.cpuprofile="$p.cpu" -test.memprofile="$p.alloc" -test.memprofilerate 32768 -test.benchmem >"raw/profile-$m-$c.txt" 2>&1
  go tool pprof -top -nodecount=30 "tmp/$m.test" "$p.cpu" >"raw/profile-$m-$c.cpu"
  go tool pprof -top -alloc_space -nodecount=30 "tmp/$m.test" "$p.alloc" >"raw/profile-$m-$c.alloc"
  rm -rf -- "$w"
 done
done
