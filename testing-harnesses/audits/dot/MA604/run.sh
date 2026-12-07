#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma604"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$r/retire-resume/reserve/." "$o/native/"
cd "$o/native"
printf '%s  %s\n' f4ab6c88a3e544ea241334bc60b19dfcad6b46353e2f00b356c48ca8d4b22e38 zeros3.go|sha256sum -c
cp "$o/code/ma604_batch_shallow_linux_test.go" .
go test -c -o "$o/native.test" >"$o/compile.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1; do
 GOMAXPROCS=1 MA604_REVERSE="$i" taskset -c "${cpus[i]}" "$o/native.test" -test.v -test.run '^TestMA604(NativeBatchLookup|ChangedSnapshotFallback)$' -test.count=3 >"$o/pin-${cpus[i]}.log" 2>&1
done
