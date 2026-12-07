#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma613";src="$r/ma611";ctl="$r/lr298"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src/native";sha256sum -c "$src/native.source.sha256")
for arm in base native;do
 mkdir -p "$o/$arm";test -s "$o/$arm/zeros3.go"||cp -al "$src/native/." "$o/$arm/"
 cd "$o/$arm"
 cp "$ctl/lr298_rotational_layout_linux_test.go" .
 if test "$arm" = native;then
   cp "$src/native/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go
   cp "$o/ma613_packed_manifest_scratch_linux_test.go" .
   git apply --no-index "$o/ma613-rotation-packed-scratch.patch";sha256sum -c "$o/pinned-pregen.sha256"
   ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
 fi
 sha256sum zeros3.go >"$o/$arm.source.sha256"
 go test -c -o "$o/$arm.test" >"$o/$arm.compile.log" 2>&1
done
cd "$o/native"
"$o/native.test" -test.v -test.run '^(TestMA613PackedWorkerOwnership|TestMA611Manifest.*|TestDF49GraphMatchesFullScan|TestDF45ProducerIdentity)$' -test.count=1 >"$o/exact.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
  raw="$o/pin-${cpus[i]}";mkdir -p "$raw"
  order=(base native alias)
  if test "$i" = 1;then order=(alias native base);fi
  for arm in "${order[@]}";do
    v="$arm";test "$arm" != alias||v=base
    cd "$o/$v";bin="$o/$v.test"
    GOMAXPROCS=1 LR298_REVERSE=$i taskset -c "${cpus[i]}" "$bin" -test.run '^TestLR298NativeRotationLocality$' -test.v -test.count=1 >"$raw/$arm.log" 2>&1
  done
done
