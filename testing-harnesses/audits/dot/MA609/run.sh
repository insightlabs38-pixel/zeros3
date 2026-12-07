#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma609";src="$r/ma607"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src/native";sha256sum -c "$src/native.source.sha256")
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$src/native/." "$o/native/"
cp "$o/ma609_profile_linux_test.go" "$o/native/"
cd "$o/native"
go test -c -o "$o/native.test" >"$o/compile.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
  arms=(steady retire)
  if test "$i" = 1; then arms=(retire steady);fi
  for arm in "${arms[@]}"; do
    p="$o/pin-${cpus[i]}-$arm"
    GOMAXPROCS=1 MA609_PROFILE="$p.pprof" MA609_MODE="$arm" taskset -c "${cpus[i]}" "$o/native.test" -test.run '^TestMA609PostRetirementAttribution$' -test.v -test.count=1 >"$p.log" 2>&1
    go tool pprof -top -nodecount 30 "$o/native.test" "$p.pprof" >"$p.flat.txt"
    go tool pprof -top -cum -nodecount 30 "$o/native.test" "$p.pprof" >"$p.cum.txt"
  done
done
