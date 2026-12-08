#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma618";src="$r/ma616"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src/native";sha256sum -c "$src/native.source.sha256")
(cd "$src/base";sha256sum -c "$src/base.source.sha256")
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$src/native/." "$o/native/"
cd "$o/native";cp "$src/native/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go
rm -- ma616_adapter_linux_test.go ma616_legacy_parity_linux_test.go
cp "$o/thin_adapter.txt" ma616_adapter_linux_test.go
cp "$o/ma618_thin_dry_linux_test.go" .
git apply --no-index "$o/ma618-thin-dry-run.patch";sha256sum -c "$o/pinned-pregen.sha256"
ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
sha256sum zeros3.go >"$o/native.source.sha256"
go test -c -o "$o/native.test" >"$o/compile.log" 2>&1
(cd "$src/gold";sha256sum -c "$src/gold.sha256") >"$o/golden-verify.log"
MA616_GOLD="$src/gold" "$o/native.test" -test.v -test.run '^(TestMA618DryPlanNativeExact|TestDF45ProducerIdentity)$' -test.count=1 >"$o/exact.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 raw="$o/pin-${cpus[i]}";mkdir -p "$raw"
 order=(base parent native alias)
 if test "$i" = 1;then order=(alias native parent base);fi
 for a in "${order[@]}";do
  cd "$src/base";bin="$src/base.test"
  if test "$a" = parent;then cd "$src/native";bin="$src/native.test";fi
  if test "$a" = native;then cd "$o/native";bin="$o/native.test";fi
  GOMAXPROCS=1 MA616_GOLD="$src/gold" taskset -c "${cpus[i]}" "$bin" -test.v -test.run '^TestMA616WholeOfflineDry$' -test.count=1 >"$raw/$a.log" 2>&1
 done
done
(cd "$src/gold";sha256sum -c "$src/gold.sha256") >"$o/golden-post.log"
