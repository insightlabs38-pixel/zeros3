#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma858/zstd-control.exit ] && [ "$(cat ma858/zstd-control.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma858/zstd-control.exit.tmp;mv ma858/zstd-control.exit.tmp ma858/zstd-control.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma858/tmp"
(cd ma858/src;gofmt -w ma858_test.go;go test -short -run '^TestMA858NativeParquetRecipeHoldouts$/^wide_zstd$' -count=1 -v -timeout=75s)>ma858/raw/zstd-control.log 2>&1
