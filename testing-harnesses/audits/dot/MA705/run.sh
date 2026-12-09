#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD";d=$(dirname "$r")
mkdir -p ma705/tmp
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$r/ma705/tmp"
for m in stock clean;do
 mkdir -p "ma705/$m"
 cp -l df60/go.mod df60/*_test.go "ma705/$m/"
 cp ma705/ma705_test.go "ma705/$m/"
 flag=0
 if [ "$m" = stock ];then cp df60/zeros3.go ma705/stock/;else test -s ma704/clean/zeros3.go;cp ma704/clean/zeros3.go ma705/clean/; flag=1;fi
 (cd ma705/$m; MA705_PATCH=$flag go test -v -run '^TestMA705SignedReserveRetry$' -count=2 -timeout=50s)>ma705/raw/"$m".log 2>&1
done
