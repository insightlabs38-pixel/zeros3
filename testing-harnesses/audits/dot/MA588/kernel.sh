#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma588";p="$d/ma580"
exec 9>"$d/.small-native-compiler.lock";flock 9
(cd "$p/native";sha256sum -c "$p/raw/source.sha256")
(cd "$o/preview";sha256sum -c "$o/raw/pinned-pregen.sha256")
export GOCACHE="$d/cache-resume" GOMAXPROCS=1 GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
go="$d/toolchain/go/bin/go"
for a in base native;do
 path="$p/native/zeros3.go";if test "$a" = native;then path="$o/preview/zeros3.go";fi
 mkdir -p "$o/kernels/$a"; cd "$o/kernels/$a"
 python3 "$o/code/freeze_pack_identity.py" "$path" pack_slot.go
 cp "$o/code/ma588_pack_positions_linux_test.go" .
 "$go" test -c -o "$o/raw/$a.test" pack_slot.go ma588_pack_positions_linux_test.go
done
for id in $(python3 -c 'import os; a=sorted(os.sched_getaffinity(0));print(a[0],a[-1])');do
 raw="$o/raw/pin-$id";mkdir -p "$raw"
 order=(base native alias)
 if test "$id" != 0;then order=(alias native base);fi
 for a in "${order[@]}";do
  v="$a";test "$v" != alias||v=base
  taskset -c "$id" "$o/raw/$v.test" -test.v -test.count=5 -test.bench '^BenchmarkMA588NativePackIdentity$' -test.benchtime=100ms >"$raw/$a.log" 2>&1
 done
done
