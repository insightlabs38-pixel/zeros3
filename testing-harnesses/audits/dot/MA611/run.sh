#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma611";src="$r/ma607";ctl="$r/ma609"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src/native";sha256sum -c "$src/native.source.sha256")
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$src/native/." "$o/native/"
cd "$o/native";cp "$src/native/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go
cp "$ctl/ma609_profile_linux_test.go" "$o/ma611_fresh_loose_rotation_linux_test.go" .
git apply --no-index "$o/ma611-short-loose-rotation.patch";sha256sum -c "$o/pinned-pregen.sha256"
ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
sha256sum zeros3.go >"$o/native.source.sha256"
go test -c -o "$o/native.test" >"$o/native.compile.log" 2>&1
"$o/native.test" -test.v -test.run '^(TestMA611Manifest.*|TestDF49GraphMatchesFullScan|TestDF48MemoDamageDetectedWithinRotation|TestDF45ProducerIdentity)$' -test.count=1 >"$o/exact.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for pin in 0 1;do
 modes=(steady retire);test "$pin" = 0||modes=(retire steady)
 for mode in "${modes[@]}";do
  raw="$o/pin-${cpus[pin]}-$mode";mkdir -p "$raw"
  order=(base native alias alias native base)
  if test "$pin" = 1;then order=(alias native base base native alias);fi
  for arm in "${order[@]}";do
   cd "$ctl/native"; bin="$ctl/native.test"
   if test "$arm" = native;then cd "$o/native";bin="$o/native.test";fi
   GOMAXPROCS=1 MA609_PROFILE="$raw/$arm.pprof" MA609_MODE="$mode" taskset -c "${cpus[pin]}" "$bin" -test.run '^TestMA609PostRetirementAttribution$' -test.v -test.count=1 >>"$raw/$arm.log" 2>&1
  done
 done
done
