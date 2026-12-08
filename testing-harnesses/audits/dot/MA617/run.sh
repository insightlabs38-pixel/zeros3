#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma617";src="$r/ma611";ctl="$r/ma615"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src/native";sha256sum -c "$src/native.source.sha256")
(cd "$ctl/base";sha256sum -c "$r/ma613/base.source.sha256")
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$src/native/." "$o/native/"
cd "$o/native";cp "$src/native/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go
cp "$ctl/ma615_pair_linux_test.go" "$r/ma613/ma613_packed_manifest_scratch_linux_test.go" "$o/ma617_gate_linux_test.go" .
git apply --no-index "$o/ma617-large-packed-rotation-scratch.patch";sha256sum -c "$o/pinned-pregen.sha256"
ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
sha256sum zeros3.go >"$o/native.source.sha256"
go test -c -o "$o/native.test" >"$o/compile.log" 2>&1
"$o/native.test" -test.v -test.run '^(TestMA617PackedSizingGate|TestMA613PackedWorkerOwnership|TestMA611Manifest.*|TestDF49GraphMatchesFullScan|TestDF45ProducerIdentity)$' -test.count=1 >"$o/exact.log" 2>&1
(cd "$ctl/gold";sha256sum -c "$ctl/golden.sha256") >"$o/golden-verify.log"
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 order=(alias native base base native alias)
 if test "$i" = 1;then order=(base native alias alias native base);fi
 for j in "${!order[@]}";do
  a="${order[j]}";raw="$o/round-$((j<3?1:2))/pin-${cpus[i]}";mkdir -p "$raw"
  cd "$ctl/base";bin="$ctl/base.test"
  if test "$a" = native;then cd "$o/native";bin="$o/native.test";fi
  GOMAXPROCS=1 MA615_GOLD="$ctl/gold" MA615_REVERSE=$((1-i)) taskset -c "${cpus[i]}" "$bin" -test.run '^TestMA615PairedExactRotation$' -test.v -test.count=1 >"$raw/$a.log" 2>&1
 done
done
(cd "$ctl/gold";sha256sum -c "$ctl/golden.sha256") >"$o/golden-post.log"
