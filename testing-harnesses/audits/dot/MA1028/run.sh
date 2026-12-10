#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1028/run.exit ] && [ "$(cat ma1028/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1028/run.exit.tmp; mv ma1028/run.exit.tmp ma1028/run.exit' EXIT
test "$(cat ma1026/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1028/tmp"
cp ma879/pristine/*_test.go ma1028/src/
cp df6566/pristine/{go.mod,*_test.go} ma1028/src/
cp ma1026/src/zeros3.go ma1028/src/
cp ma1026/raw/input-pins.txt ma1028/raw/
gofmt -w ma1028/src/ma1028_test.go
(cd ma1028/src;go test -short -v -run '^TestMA1028BudgetedTranslation$' -count=1 -timeout=330s)>ma1028/raw/matrix.log 2>&1
