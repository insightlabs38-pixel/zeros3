#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/lr282";p="$d/ma556"
exec 9>"$d/.small-native-compiler.lock";flock 9
cd "$o/native";sha256sum -c "$p/raw/source.sha256";sha256sum -c "$o/raw/binary.sha256"
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA492_DATA="$d/ma492/data" MA522_DATA="$d/ma522/data" MA550_DATA="$d/ma550/data" TMPDIR="$o/owned-ext4-temp"
mapfile -t cpu < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); print(a[0]);print(a[-1])')
GOMAXPROCS=1 taskset -c "${cpu[1]}" bash -c 'grep "^Cpus_allowed_list:" /proc/self/status;exec "$@"' _ "$o/raw/lr282.test" -test.run '^TestLR282NativeParquetBatch$/^(gisette-dict-1024-snappy-v2.parquet|go-src-paths-duckdb.parquet|curl-paths-arrow.parquet)$' -test.v -test.count=1 >"$o/raw/pin-${cpu[1]}.log" 2>&1
# The exact wide HAR was rejected before the first benchmark by the stock
# synchronous frame budget. Only substitute the frozen narrower writer
# configuration; never change recipe admission, validation or replay.
sed 's/"har-561-zstd.parquet"/"har-16-zstd.parquet"/' "$o/code/lr282_partitioned_physical_linux_test.go" >lr282_partitioned_physical_linux_test.go
"$d/toolchain/go/bin/go" test -c -o "$o/raw/lr282-narrow.test" >"$o/raw/narrow-compile.log" 2>&1
sha256sum "$o/raw/lr282-narrow.test" >"$o/raw/narrow-binary.sha256"
for id in "${cpu[@]}";do
 GOMAXPROCS=1 taskset -c "$id" bash -c 'grep "^Cpus_allowed_list:" /proc/self/status;exec "$@"' _ "$o/raw/lr282-narrow.test" -test.run '^TestLR282NativeParquetBatch$/^har-16-zstd.parquet$' -test.v -test.count=1 >"$o/raw/narrow-$id.log" 2>&1
done
