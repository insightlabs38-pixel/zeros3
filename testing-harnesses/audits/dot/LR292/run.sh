#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/lr292";r="$d/lr291"
exec 9>"$d/.small-native-compiler.lock";flock 9
grep -q '^--- PASS: TestLR291TypedNativeValueStreams' "$r/raw/native.log"
export GOCACHE="$d/cache-resume" GOMAXPROCS=1 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local LR292_DATA="$r/input"
go="$d/toolchain/go/bin/go"
cd "$o/code"
"$go" version >"$o/raw/toolchain.log"
sha256sum "$LR292_DATA"/*.f64 >"$o/raw/typed-inputs.sha256"
"$go" test -c -o "$o/raw/lr292.test" native_float_frames.go native_float_frames_test.go >"$o/raw/compile.log" 2>&1
"$o/raw/lr292.test" -test.run '^Test(ExactFrameBoundaries|TypedFrameRate)$' -test.v -test.count=1 >"$o/raw/exact.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 LR292_REVERSE="$i" taskset -c "${cpus[i]}" "$o/raw/lr292.test" -test.run '^$' -test.bench '^BenchmarkTypedFrame$' -test.benchmem -test.benchtime=75ms -test.count=5 >"$o/raw/pin-${cpus[i]}.log" 2>&1
done
