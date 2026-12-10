#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma860/run.exit ] && [ "$(cat ma860/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma860/run.exit.tmp;mv ma860/run.exit.tmp ma860/run.exit' EXIT
test "$(cat ma859/qualify.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma860/tmp"
cp ma858/data/*.parquet ma860/data/
python ma860/generate.py
gofmt -w ma860/src/{zeros3.go,ma860_test.go}
(cd ma860/src;go test -short -run '^TestMA860NativeParquetWholeAndReachability$' -count=1 -v -timeout=185s)>ma860/raw/matrix.log 2>&1
