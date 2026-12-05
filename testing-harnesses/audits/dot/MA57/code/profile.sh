#!/bin/bash
set -euo pipefail
fixture=${1:?prepared native store}
for m in stock selected;do
 w=$(mktemp -d "$PWD/tmp/ma57-native.XXXXXXXX");cp -a "$fixture"/. "$w/"
 p="tmp/ma57-prof-$m"
 MA57_NATIVE_STORE="$w" GOMAXPROCS=1 taskset -c 5 "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkMA57Native$' -test.benchtime 1s -test.cpuprofile="$p.cpu" -test.memprofile="$p.alloc" -test.memprofilerate 32768 -test.benchmem >"raw/profile-$m.txt" 2>&1
 go tool pprof -top -nodecount=35 "tmp/$m.test" "$p.cpu" >"raw/profile-$m.cpu"
 go tool pprof -top -alloc_space -nodecount=35 "tmp/$m.test" "$p.alloc" >"raw/profile-$m.alloc"
 rm -rf -- "$w"
done
