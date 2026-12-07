#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}
o="$d/ma531"
exec 9>"$d/.small-native-compiler.lock";flock 9
mkdir -p "$o/native"
test -s "$o/native/zeros3.go" || cp -al "$d/ma519/native/." "$o/native/"
cp "$o/code/ma531_raw_page_copy_census_test.go" "$o/native/"
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data"
cd "$o/native"
sha256sum -c "$d/ma519/raw/source.sha256"
"$d/toolchain/go/bin/go" test -run '^TestMA531RawPageCopyCensus$' -v -count=1 >"$o/raw/census.log" 2>&1
