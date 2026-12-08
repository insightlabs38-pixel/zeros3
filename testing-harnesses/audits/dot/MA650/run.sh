#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d="$(dirname "$r")"
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
gofmt -w ma650/{stock,cursor}/zeros3.go
for mode in stock cursor; do (cd "ma650/$mode"; go test -c -o ../$mode.test ) > "ma650/$mode.compile.log" 2>&1; done
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1; do
 pin="${cpus[i]}"; mkdir -p "ma650/pin-$pin"
 order=(stock cursor alias); if test "$i" = 1; then order=(alias cursor stock); fi
 for a in "${order[@]}"; do v=$a;test "$a" != alias || v=stock
  (cd "ma650/$v"; GOMAXPROCS=1 taskset -c "$pin" "../$v.test" -test.v -test.run '^TestMA650ReopenedEviction$' -test.count=3) >"ma650/pin-$pin/$a.log" 2>&1
 done
done
