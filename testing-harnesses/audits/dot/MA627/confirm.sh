#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma627"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
export MA627_GOLD="${MA627_GOLD:-$o/seed}"
for x in smoke scale;do
 (cd "$MA627_GOLD/$x";sha256sum -c "$o/seed-$x.sha256") >"$o/confirm-seed-$x.log"
done
out="$o/confirm";mkdir -p "$out"
for a in base alias native;do
  cd "$o/$a";sha256sum -c "$o/$a.source.sha256"
  cp "$o/ma627_apply_linux_test.go" .;go test -c -o "$out/$a.test" >"$out/$a.compile.log" 2>&1
  MA627_SEED="$MA627_GOLD/smoke" "$out/$a.test" -test.v -test.run '^TestMA627ApplyPaired$' >"$out/smoke-$a.log" 2>&1
done
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 mkdir -p "$out/pin-${cpus[i]}"
 order=(alias native base)
 if test "$i" = 1;then order=(base native alias);fi
 for a in "${order[@]}";do
  cd "$o/$a"
  GOMAXPROCS=1 MA627_SEED="$MA627_GOLD/scale" MA627_SCALE=1 MA627_REVERSE=$((1-i)) taskset -c "${cpus[i]}" "$out/$a.test" -test.v -test.run '^TestMA627ApplyPaired$' >"$out/pin-${cpus[i]}/$a.log" 2>&1
 done
done
