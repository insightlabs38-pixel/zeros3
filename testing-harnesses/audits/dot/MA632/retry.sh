#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma632";gold="$r/ma616/gold"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
export MA627_SEED="${MA627_SEED:-$r/ma627/seed/smoke}"
(cd "$o/base";sha256sum -c "$o/base.source.sha256")
(cd "$gold";sha256sum -c "$r/ma616/gold.sha256") >"$o/retry-gold-verify.log"
cd "$o/native";sha256sum -c "$o/native.source.sha256"
cp "$o/ma632_scope_linux_test.go" .
go test -c -o "$o/retry-native.test" >"$o/retry-compile.log" 2>&1
"$o/retry-native.test" -test.v -test.run '^TestMA632CanonicalLegacyPartRoots$' -test.count=8 >"$o/retry-legacy.log" 2>&1
"$o/retry-native.test" -test.v -test.run '^(TestMA632.*|TestMA627ApplyPaired|TestTierPolicy_.*|TestDF45ProducerIdentity)$' -test.count=1 >"$o/retry-exact.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 mkdir -p "$o/pin-${cpus[i]}"
 order=(base native alias);if test "$i" = 1;then order=(alias native base);fi
 for a in "${order[@]}";do
  wd="$o/base";bin="$o/base.test"
  if test "$a" = native;then wd="$o/native";bin="$o/retry-native.test";fi
  cd "$wd"
  MA620_GOLD="$gold" MA620_REVERSE=$i GOMAXPROCS=1 taskset -c "${cpus[i]}" "$bin" -test.v -test.run '^TestMA620FullDryRunPaired$' >"$o/pin-${cpus[i]}/$a.log" 2>&1
 done
done
