#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma602"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=1 GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$o/preview";sha256sum -c "$o/pinned-pregen.sha256")
printf '%s  %s\n' f4ab6c88a3e544ea241334bc60b19dfcad6b46353e2f00b356c48ca8d4b22e38 "$r/retire-resume/reserve/zeros3.go"|sha256sum -c
for a in base native;do
 p="$r/retire-resume/reserve/zeros3.go";test "$a" = base||p="$o/preview/zeros3.go"
 mkdir -p "$o/kernel-$a";cd "$o/kernel-$a"
 python3 "$o/code/extract.py" "$p" table.go
 cp "$o/code/table_linux_test.go" .;go test -c -o "$o/$a.test" table.go table_linux_test.go
done
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 raw="$o/pin-${cpus[i]}";mkdir -p "$raw";order=(base native alias);test "$i" = 0||order=(alias native base)
 for a in "${order[@]}";do
  v=$a;test "$v" != alias||v=base
  taskset -c "${cpus[i]}" "$o/$v.test" -test.v -test.count=5 -test.bench '^BenchmarkMA602Growth$' -test.benchtime=75ms >"$raw/$a.log"
 done
done
