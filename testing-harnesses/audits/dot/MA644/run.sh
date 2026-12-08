#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma644";src="$r/ma639/composed"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src";sha256sum -c "$r/ma639/composed-source.sha256")
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$src/." "$o/native/"
cd "$o/native"
python3 "$o/prepare.py" "$src/zeros3.go" trial.go.bak
python3 "$r/ma638/prepare.py" trial.go.bak tmp.go.bak;mv tmp.go.bak zeros3.go;gofmt -w zeros3.go
cp "$o/native_linux_test.go" ma644_native_linux_test.go
cp "$o/abort_linux_test.go" ma644_abort_linux_test.go
go test -c -o "$o/native.test" >"$o/compile.log" 2>&1
 "$o/native.test" -test.v -test.run "^TestMA644OnlineReportOnCancel$" -test.count=1 >"$o/abort.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 pin="${cpus[i]}";mkdir -p "$o/pin-$pin"
 order=(base native alias);if test "$i" = 1;then order=(alias native base);fi
 for a in "${order[@]}";do
  if test "$a" = native;then b="$o/native.test";f=1;cd "$o/native";rx='^TestMA644OnlineReportCadence$';else b="$r/ma643/native.test";f=0;cd "$r/ma643/native";rx='^TestMA643OffloadCachePhase$';fi
  MA644_REPORT_ONCE=$f GOMAXPROCS=1 taskset -c "$pin" "$b" -test.v -test.run "$rx" -test.count=2 >"$o/pin-$pin/$a.log" 2>&1
 done
done
