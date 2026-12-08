#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma632";b="$r/ma631";out="$o/apply"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
export MA631_SEED="${MA631_SEED:-$b/seed}" MA627_SEED="${MA627_SEED:-$r/ma627/seed/smoke}"
mkdir -p "$out"
(cd "$MA631_SEED";sha256sum -c "$b/seed.sha256") >"$out/seed-verify.log"
for a in base native;do
  cd "$o/$a"
  sha256sum -c "$o/$a.source.sha256"
  rm -f ma631_healthy_apply_linux_test.go
  cp "$b/ma631_healthy_apply_linux_test.go" .
  go test -c -o "$out/$a.test" >"$out/$a.compile.log" 2>&1
  "$out/$a.test" -test.v -test.run '^(TestMA627ApplyPaired|TestMA631FailedApplyRefusal)$' -test.count=1 >"$out/$a.exact.log" 2>&1
done
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
  mkdir -p "$out/pin-${cpus[i]}"
  order=(alias native base)
  if test "$i" = 1;then order=(base native alias);fi
  for a in "${order[@]}";do
    v=$a;test "$v" != alias||v=base
    cd "$o/$v"
    MA627_REVERSE=$i GOMAXPROCS=1 taskset -c "${cpus[i]}" "$out/$v.test" -test.v -test.run '^TestMA631NativeThinApply$' -test.count=1 >"$out/pin-${cpus[i]}/$a.log" 2>&1
  done
done
