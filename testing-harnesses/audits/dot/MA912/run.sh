#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma912/run.exit ] && [ "$(cat ma912/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma912/run.exit.tmp; mv ma912/run.exit.tmp ma912/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma912/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma912/src/
test "$(cat ma907/qualify.exit)" = 0
cp ma907/source/zeros3.go ma912/src/
gofmt -w ma912/src/{zeros3.go,ma912_test.go}
(cd ma912/src;go test -short -run '^TestMA912CARCacheMemory$' -count=1 -v -timeout=240s)>ma912/raw/matrix.log 2>&1
