#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma861/run.exit ] && [ "$(cat ma861/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma861/run.exit.tmp;mv ma861/run.exit.tmp ma861/run.exit' EXIT
test "$(cat ma859/qualify.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma861/tmp"
cp ma858/data/*.parquet ma861/data/
python ma861/generate.py
gofmt -w ma861/src/{zeros3.go,ma861_test.go}
(cd ma861/src;go test -short -run '^TestMA861NativeParquetMembersNoAssembly$' -count=1 -v -timeout=195s)>ma861/raw/matrix.log 2>&1
