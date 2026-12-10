#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma857/run.exit ] && [ "$(cat ma857/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma857/run.exit.tmp;mv ma857/run.exit.tmp ma857/run.exit' EXIT
test "$(cat ma854/qualify.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma857/tmp"
prefix=zeros3-ed7845dbe22cbea82ff60203d6208f77333a4e24/testing-harnesses/z3/parquetz3/testdata
a=()
for f in pa_snappy_v1 pa_snappy_v2 pa_rg500 pa_zstd_v1 dd_snappy pa_lz4_raw;do a+=("$prefix/$f.parquet");done
tar --strip-components=5 -xzf df63.tar.gz -C ma857/data "${a[@]}"
sha256sum ma857/data/*.parquet >ma857/raw/fixtures.txt
python ma857/generate.py
gofmt -w ma857/src/{zeros3.go,ma857_test.go}
(cd ma857/src;go test -short -run '^TestMA857NativeParquetRangeRecipeCost$' -count=1 -v -timeout=195s)>ma857/raw/matrix.log 2>&1
