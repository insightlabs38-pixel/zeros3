#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
d=$(dirname "$PWD")
sha256sum -c expected-f64.sha256
export GOCACHE="$d/cache" GOMAXPROCS=1 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local LR292_DATA="$PWD/inputs"
exec 9>"$d/.small-native-compiler.lock";flock 9
cd code
"$d/toolchain/go/bin/go" test -c -o ../lr292.test native_float_frames.go native_float_frames_test.go
../lr292.test -test.run '^Test(ExactFrameBoundaries|TypedFrameRate)$' -test.v >../logs/lr292-exact.log
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for j in 0 1;do LR292_REVERSE="$j" taskset -c "${cpus[j]}" ../lr292.test -test.run '^$' -test.bench '^BenchmarkTypedFrame$' -test.benchmem -test.benchtime=75ms -test.count=5 >"../logs/lr292-pin-${cpus[j]}.log";done
