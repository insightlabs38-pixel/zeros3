#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}; o="$d/ma541"
exec 9>"$d/.small-native-compiler.lock"; flock 9
(cd "$o/raw";sha256sum -c binaries.sha256)
export GOMAXPROCS=2 MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data"
cd "$o/native"
"$o/raw/native.test" -test.run '^TestMA533SignedNativeRanges$' -test.v -test.count=1 > "$o/raw/signed-parquet.log" 2>&1
