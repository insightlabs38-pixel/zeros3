#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma619";src="$r/ma618";gold="$r/ma616"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src/native";sha256sum -c "$src/native.source.sha256")
(cd "$gold/gold";sha256sum -c "$gold/gold.sha256") >"$o/golden-verify.log"
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$src/native/." "$o/native/"
cp "$o/ma619_policy_index_linux_test.go" "$o/native/"
cd "$o/native"
go test -c -o "$o/native.test" >"$o/compile.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
  GOMAXPROCS=1 MA619_GOLD="$gold/gold" MA619_REVERSE=$i taskset -c "${cpus[i]}" "$o/native.test" -test.v -test.run '^(TestMA619PolicyResolverParity|TestMA619NativeRootPolicyCosts)$' -test.count=1 >"$o/pin-${cpus[i]}.log" 2>&1
done
