#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma642";src="$r/ma637/native"
exec 9>"$d/.small-native-compiler.lock";flock 9
test "$(df --output=avail -k . | tail -1)" -gt 1048576
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src";sha256sum -c "$r/ma637/source.sha256")
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$src/." "$o/native/"
cd "$o/native"
python3 "$r/ma638/prepare.py" "$src/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go;gofmt -w zeros3.go
cp "$o/native_linux_test.go" ma642_native_linux_test.go
go test -c -o "$o/native.test" >"$o/compile.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for pin in "${cpus[@]}";do
 GOMAXPROCS=1 taskset -c "$pin" "$o/native.test" -test.v -test.run '^TestMA642LargeOffloadSnapshotCost$' -test.count=2 >"$o/pin-$pin.log" 2>&1
done
