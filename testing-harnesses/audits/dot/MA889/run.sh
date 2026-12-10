#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma889/run.exit ] && [ "$(cat ma889/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma889/run.exit.tmp; mv ma889/run.exit.tmp ma889/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma889/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma889/src/
cp ma886/data/*.sst ma889/data/
sha256sum ma889/data/*.sst >ma889/raw/fixtures.txt
python ma889/generate.py
python ma889/make-test.py
gofmt -w ma889/src/{zeros3.go,ma889_native_test.go,ma889_prefix_test.go}
(cd ma889/src;go test -short -run '^(TestMA889ExactSnappyPredictorEnds|TestMA889NativeSSTPredictorScratch)$' -count=1 -v -timeout=270s)>ma889/raw/matrix.log 2>&1
