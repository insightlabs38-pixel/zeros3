#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd ma653/source;go test -c -o ../screen.test) >ma653/compile.log 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 pin="${cpus[i]}"; mkdir -p "ma653/pin-$pin"; order=(base reader records both alias); if test "$i" = 1;then order=(alias both records reader base);fi
 for a in "${order[@]}";do case "$a" in base|alias) v=0;;reader) v=1;;records) v=2;;both) v=3;; esac
 (cd ma653/source; MA653_VARIANT=$v GOMAXPROCS=1 taskset -c "$pin" ../screen.test -test.v -test.run '^TestMA653NativeVerificationBuffers$' -test.count=2) >"ma653/pin-$pin/$a.log" 2>&1
 done
done
