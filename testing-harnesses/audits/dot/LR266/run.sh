#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}; o="$d/lr266"
exec 9>"$d/.small-native-compiler.lock"; flock 9
mkdir -p "$o/native"
test -s "$o/native/zeros3.go" || cp -al "$d/ma519/native/." "$o/native/"
cd "$o/native"
sha256sum -c "$d/ma519/raw/source.sha256"
cp "$o/code/lr266_native_pack_residency_linux_test.go" .
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA492_DATA="$d/ma492/data"
go="$d/toolchain/go/bin/go"
"$go" test -c -o "$o/raw/native.test" >"$o/raw/compile.log" 2>&1
(cd "$o/raw"; sha256sum native.test)> "$o/raw/binary.sha256"
GOMAXPROCS=1 "$o/raw/native.test" -test.run '^TestLR266NativePackResidency$' -test.v -test.count=1 >"$o/raw/exact.log" 2>&1
python3 "$o/code/summarize.py" "$o/raw/exact.log" >"$o/raw/summary.tsv"
