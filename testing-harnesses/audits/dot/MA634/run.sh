#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma634";src="$r/ma630/composed"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
export LR304_CORPUS="$r/lr297/corpus"
(cd "$r/lr297";sha256sum -c "$r/lr304/corpus.sha256") >"$o/corpus-verify.log"
(cd "$src";sha256sum -c "$r/ma630/composed-source.sha256")
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$src/." "$o/native/"
cd "$o/native"
for f in lr304_native_density_linux_test.go lr306_native_eligibility_linux_test.go ma634_move_profile_linux_test.go;do rm -f "$f";done
cp "$r/lr304/lr304_native_density_linux_test.go" "$r/lr306/lr306_native_eligibility_linux_test.go" "$o/ma634_move_profile_linux_test.go" .
go test -c -o "$o/native.test" >"$o/compile.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 GOMAXPROCS=1 LR306_REVERSE=$i taskset -c "${cpus[i]}" "$o/native.test" -test.v -test.run '^TestMA634NativeWholeMoveProofSpan$' -test.count=1 >"$o/pin-${cpus[i]}.log" 2>&1
done
