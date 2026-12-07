#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}
o="$d/lr263"
exec 9>"$d/.small-native-compiler.lock"; flock 9
test -s "$d/ma511/raw/binary.sha256"
mkdir -p "$o/native"
test -s "$o/native/zeros3.go" || cp -al "$d/ma511/extent/." "$o/native/"
cp "$o/code/lr263_bounded_prefetch_test.go" "$o/native/"
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA492_DATA="$d/ma492/data"
cd "$o/native"
"$d/toolchain/go/bin/go" test -v -run '^TestLR263BoundedPrefetch$' -count=1 >"$o/raw/native.log" 2>&1
