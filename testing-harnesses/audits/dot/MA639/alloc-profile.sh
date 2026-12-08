#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma639"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=1 GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
for a in base native;do
 if test "$a" = base;then b="$r/ma638/native.test";else b="$o/native.test";fi
 cd "$o/native"
 "$b" -test.v -test.run '^TestMA638RemoteDiskPressure$/files-768/pressure-true$' -test.count=1 -test.memprofilerate=1 -test.memprofile="$o/$a.heap.pb.gz" >"$o/$a.alloc-test.log" 2>&1
 go tool pprof -top -nodecount=30 -alloc_space -unit=bytes -focus='reconcile(All|File)' "$b" "$o/$a.heap.pb.gz" >"$o/$a.alloc-space.txt" 2>&1
 go tool pprof -top -nodecount=30 -alloc_objects -focus='reconcile(All|File)' "$b" "$o/$a.heap.pb.gz" >"$o/$a.alloc-objects.txt" 2>&1
done
