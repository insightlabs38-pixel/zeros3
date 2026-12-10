#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma862/run.exit ] && [ "$(cat ma862/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma862/run.exit.tmp;mv ma862/run.exit.tmp ma862/run.exit' EXIT
test "$(cat ma854/qualify.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma862/tmp"
prefix=zeros3-ed7845dbe22cbea82ff60203d6208f77333a4e24/testing-harnesses/z3/sstz3/testdata
a=()
for f in pebble-v7 pebble-zstd rocksdb-zstd rocksdb_lz4_small rocksdb_lz4hc_small;do a+=("$prefix/$f.sst");done
tar --strip-components=5 -xzf df63.tar.gz -C ma862/data "${a[@]}"
sha256sum ma862/data/*.sst >ma862/raw/fixtures.txt
python ma862/generate.py
gofmt -w ma862/src/{zeros3.go,ma862_test.go}
(cd ma862/src;go test -short -run '^TestMA862NativeSSTPreparedRangeCost$' -count=1 -v -timeout=195s)>ma862/raw/matrix.log 2>&1
