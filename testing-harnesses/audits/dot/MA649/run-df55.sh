#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$r")"
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH" LR304_CORPUS="$r/ma649/corpus" MA646_SEEDS="$r/ma649/seeds"
(cd ma649; sha256sum -c corpus.sha256) > ma649/corpus.log
gofmt -w ma649/{base,direct,combined}/zeros3.go
for mode in base direct combined; do ( cd "ma649/$mode"; go test -c -o ../$mode.test ) > "ma649/$mode.compile.log" 2>&1; done
(cd ma649/base; MA646_CREATE=1 ../base.test -test.v -test.run '^TestMA646BuildSharedSeeds$' -test.count=1) > ma649/seed.log 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 pin="${cpus[i]}"; mkdir -p "ma649/pin-$pin"; order=(base direct combined alias); if test "$i" = 1;then order=(alias combined direct base);fi
 for a in "${order[@]}";do v=$a; test "$v" != alias || v=base
 (cd "ma649/$v"; MA646_REVERSE=$i GOMAXPROCS=1 taskset -c "$pin" "../$v.test" -test.v -test.run '^TestMA646DryOwnership$' -test.count=1) >"ma649/pin-$pin/$a.log" 2>&1
 done
done
