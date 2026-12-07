#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/lr280";top="$d/ma556"
exec 9>"$d/.small-native-compiler.lock";flock 9
mkdir -p "$o/native" "$o/owned-ext4-temp"
test "$(stat -f -c %T "$o/owned-ext4-temp")" = ext2/ext3
test -s "$o/native/zeros3.go" || cp -al "$top/native/." "$o/native/"
cd "$o/native";sha256sum -c "$top/raw/source.sha256"
cp "$o/code/lr280_parquet_batch_geometry_linux_test.go" .
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data" MA550_DATA="$d/ma550/data" TMPDIR="$o/owned-ext4-temp"
"$d/toolchain/go/bin/go" test -c -o "$o/raw/lr280.test" >"$o/raw/compile.log" 2>&1
sha256sum "$o/raw/lr280.test" >"$o/raw/binary.sha256"
for id in $(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); print(a[0],a[-1])');do
 GOMAXPROCS=1 taskset -c "$id" bash -c 'grep "^Cpus_allowed_list:" /proc/self/status; exec "$@"' _ "$o/raw/lr280.test" -test.run '^TestLR280NativeParquetBatch$' -test.v -test.count=1 >"$o/raw/pin-$id.log" 2>&1
done
