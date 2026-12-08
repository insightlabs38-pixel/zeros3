#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma639";src="$r/ma632/composed"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src";sha256sum -c "$r/ma632/composed-source.sha256")
test -x "$r/ma638/native.test"
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$src/." "$o/native/"
cd "$o/native"
python3 "$o/prepare.py" "$src/zeros3.go" plain.go.bak
python3 "$r/ma638/prepare.py" plain.go.bak tmp.go.bak;mv tmp.go.bak zeros3.go;gofmt -w zeros3.go
sha256sum zeros3.go >"$o/instrumented.sha256"
cp "$r/ma638/native_linux_test.go" ma638_native_linux_test.go
go test -c -o "$o/native.test" >"$o/compile.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 pin="${cpus[i]}";mkdir -p "$o/pin-$pin"
 order=(base native alias);if test "$i" = 1;then order=(alias native base);fi
 for a in "${order[@]}";do
  if test "$a" = native;then b="$o/native.test";cd "$o/native";else b="$r/ma638/native.test";cd "$r/ma638/native";fi
  GOMAXPROCS=1 taskset -c "$pin" "$b" -test.v -test.run '^TestMA638RemoteDiskPressure$' -test.count=5 >"$o/pin-$pin/$a.log" 2>&1
 done
done
