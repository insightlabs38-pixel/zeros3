#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1030/run.exit ] && [ "$(cat ma1030/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1030/run.exit.tmp; mv ma1030/run.exit.tmp ma1030/run.exit' EXIT
test "$(cat ma1026/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1030/tmp"
cp ma879/pristine/*_test.go ma1030/src/
cp df6566/pristine/{go.mod,*_test.go} ma1030/src/
cp ma1026/src/zeros3.go ma1030/src/
sha256sum ma849/archives/{jq-1.6.tar.gz,jq-1.7.tar.gz,release-1.26.3.tar.gz,release-1.28.0.tar.gz,curl-8_15_0.tar.gz,curl-8_17_0.tar.gz} >ma1030/raw/input-pins.txt
gofmt -w ma1030/src/ma1030_test.go
(cd ma1030/src;go test -short -v -run '^TestMA1030BudgetedTranslation$' -count=1 -timeout=330s)>ma1030/raw/matrix.log 2>&1
