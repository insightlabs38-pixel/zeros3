#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma637";src="$r/ma635/candidate"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src";sha256sum -c "$r/ma635/candidate.source.sha256")
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$src/." "$o/native/"
cd "$o/native";cp "$o/native_linux_test.go" ma637_native_linux_test.go
python3 "$o/prepare.py" "$src/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go;gofmt -w zeros3.go
sha256sum -c "$o/pregen.sha256"
ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
sha256sum zeros3.go >"$o/source.sha256"
go test -c -o "$o/native.test" >"$o/compile.log" 2>&1
MA635_LAZY=1 "$o/native.test" -test.v -test.run '^(TestMA635WarmRange|TestMA635InitialSnapshotOnMiss|TestMA637DisabledRetainsEagerSnapshot|TestPackRun_.*|TestDF45ProducerIdentity)$' -test.count=1 >"$o/exact.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 dir="$o/pin-${cpus[i]}";mkdir -p "$dir"
 order=(base native candidate);if test "$i" = 1;then order=(candidate native base);fi
 for a in "${order[@]}";do
  if test "$a" = native;then b="$o/native.test";lazy=1;cd "$o/native";else b="$r/ma635/$a.control.test";lazy=0;test "$a" != candidate||lazy=1;cd "$r/ma635/$a";fi
  MA635_BENCH=1 MA635_LAZY=$lazy MA635_REVERSE=$i GOMAXPROCS=1 taskset -c "${cpus[i]}" "$b" -test.v -test.run '^TestMA635(WarmRange|Controls)$' -test.count=1 >"$dir/$a.log" 2>&1
 done
done
