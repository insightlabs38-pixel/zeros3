#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch};o="$d/ma595";p="$d/ma585"
exec 9>"$d/.small-native-compiler.lock";flock 9
(cd "$p/native";sha256sum -c "$p/raw/source.sha256")
(cd "$o/preview";sha256sum -c "$o/raw/pinned-pregen.sha256")
export GOCACHE="$d/cache-resume" GOMAXPROCS=1 GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
go="$d/toolchain/go/bin/go"
for a in base native;do
 path="$p/native/zeros3.go";test "$a" = base || path="$o/preview/zeros3.go"
 mkdir -p "$o/kernels/$a";cd "$o/kernels/$a"
 python3 "$o/code/freeze.py" "$path" digest_table.go
 cp "$o/code/ma595_full_check_linux_test.go" .
 "$go" test -c -o "$o/raw/$a.test" digest_table.go ma595_full_check_linux_test.go
done
for id in $(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0],a[-1])');do
 raw="$o/raw/pin-$id";mkdir -p "$raw"
 order=(base native alias)
 if test "$id" != 0;then order=(alias native base);fi
 for a in "${order[@]}";do
  v="$a";test "$v" != alias || v=base
  taskset -c "$id" "$o/raw/$v.test" -test.v -test.count=5 -test.bench '^BenchmarkMA595CheckReserve$' -test.benchtime=75ms >"$raw/$a.log" 2>&1
 done
done
