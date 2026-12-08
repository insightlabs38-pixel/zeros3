#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma622";src="$r/ma621";gold="$r/ma616"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src/native";sha256sum -c "$src/native.source.sha256")
(cd "$gold/gold";sha256sum -c "$gold/gold.sha256") >"$o/gold-verify.log"
for a in base native;do
 mkdir -p "$o/$a";test -s "$o/$a/zeros3.go"||cp -al "$src/native/." "$o/$a/"
 cd "$o/$a";cp "$r/ma620/ma620_full_tier_linux_test.go" .
 if test "$a" = native;then
   cp "$src/native/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go
   cp "$r/ma620/ma620_prefix_differential_linux_test.go" .
   git apply --no-index "$r/ma620/ma620-tier-prefix-index.patch";sha256sum -c "$o/pinned-pregen.sha256"
   ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
 fi
 sha256sum zeros3.go >"$o/$a.source.sha256"
 go test -c -o "$o/$a.test" >"$o/$a.compile.log" 2>&1
done
cd "$o/native"
"$o/native.test" -test.v -test.run '^(TestMA620IndexedResolverMatchesOriginal|TestDF45ProducerIdentity|TestTierPolicy_RuleResolution|TestDF51EncoderGolden)$' -test.count=1 >"$o/exact.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 raw="$o/pin-${cpus[i]}";mkdir -p "$raw"
 order=(base native alias)
 if test "$i" = 1;then order=(alias native base);fi
 for a in "${order[@]}";do
  v="$a";test "$v" != alias||v=base;cd "$o/$v"
  GOMAXPROCS=1 MA620_GOLD="$gold/gold" MA620_REVERSE=$i taskset -c "${cpus[i]}" "$o/$v.test" -test.v -test.run '^TestMA620FullDryRunPaired$' -test.count=1 >"$raw/$a.log" 2>&1
 done
done
