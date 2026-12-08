#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma616";src="$r/ma611"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src/native";sha256sum -c "$src/native.source.sha256")
for a in base native;do
 mkdir -p "$o/$a";test -s "$o/$a/zeros3.go"||cp -al "$src/native/." "$o/$a/"
 cd "$o/$a";cp "$o/ma616_native_tier_linux_test.go" .
 if test "$a" = native;then
   cp "$src/native/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go
   cp "$o/ma616_legacy_parity_linux_test.go" .
   cp "$o/binary_adapter.txt" ma616_adapter_linux_test.go
   git apply --no-index "$o/ma616-offline-binary-tier-observer.patch";sha256sum -c "$o/pinned-pregen.sha256"
   ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
 else cp "$o/legacy_adapter.txt" ma616_adapter_linux_test.go;fi
 sha256sum zeros3.go >"$o/$a.source.sha256"
 go test -c -o "$o/$a.test" >"$o/$a.compile.log" 2>&1
done
if ! test -s "$o/gold.sha256";then
 mkdir -p "$o/gold";cd "$o/base"
 MA616_EXPORT="$o/gold" "$o/base.test" -test.v -test.run '^TestMA616ExportTierGold$' -test.count=1 >"$o/export.log" 2>&1
 (cd "$o/gold";find . -type f -print0|sort -z|xargs -0 sha256sum) >"$o/gold.sha256"
fi
(cd "$o/gold";sha256sum -c "$o/gold.sha256") >"$o/gold-verify.log"
sha256sum "$o/gold.sha256"|sed 's# .*#  gold.sha256#' >"$o/golden-manifest.sha256"
cd "$o/native"
MA616_GOLD="$o/gold" "$o/native.test" -test.v -test.run '^(TestMA616LegacyExactParity|TestMA616NoncanonicalDoesNotRetarget|TestDF45ProducerIdentity)$' -test.count=1 >"$o/exact.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 raw="$o/pin-${cpus[i]}";mkdir -p "$raw"
 order=(base native alias)
 if test "$i" = 1;then order=(alias native base);fi
 for a in "${order[@]}";do
  v="$a";test "$v" != alias||v=base;cd "$o/$v"
  GOMAXPROCS=1 MA616_GOLD="$o/gold" taskset -c "${cpus[i]}" "$o/$v.test" -test.v -test.run '^TestMA616WholeOfflineDry$' -test.count=1 >"$raw/$a.log" 2>&1
 done
done
(cd "$o/gold";sha256sum -c "$o/gold.sha256") >"$o/gold-post.log"
