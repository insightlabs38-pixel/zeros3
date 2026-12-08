#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma635"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
for a in base candidate;do
 cd "$o/$a";sha256sum -c "$o/$a.source.sha256";cp "$o/controls_linux_test.go" ma635_controls_linux_test.go
 go test -c -o "$o/$a.control.test" >"$o/$a.control.compile.log" 2>&1
done
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 dir="$o/pin-${cpus[i]}";mkdir -p "$dir"
 order=(base candidate alias);if test "$i" = 1;then order=(alias candidate base);fi
 for a in "${order[@]}";do
  v=$a;test "$v" != alias || v=base
  cd "$o/$v"
  MA635_BENCH=1 MA635_REVERSE=$i GOMAXPROCS=1 taskset -c "${cpus[i]}" "$o/$v.control.test" -test.v -test.run '^TestMA635Controls$' -test.count=1 >"$dir/$a.control.log" 2>&1
 done
done
