#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/lr298";src="$r/ma607"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src/native";sha256sum -c "$src/native.source.sha256")
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$src/native/." "$o/native/"
cp "$o/lr298_rotational_layout_linux_test.go" "$o/native/"
cd "$o/native"
go test -c -o "$o/native.test" >"$o/compile.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
  GOMAXPROCS=1 LR298_REVERSE=$i taskset -c "${cpus[i]}" "$o/native.test" -test.v -test.run '^TestLR298NativeRotationLocality$' -test.count=1 >"$o/pin-${cpus[i]}.log" 2>&1
done
