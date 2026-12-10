#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma893/run.exit ] && [ "$(cat ma893/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma893/run.exit.tmp; mv ma893/run.exit.tmp ma893/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma893/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma893/src/
cp ma886/data/*.sst ma893/data/
sha256sum ma893/data/*.sst >ma893/raw/fixtures.txt
python ma893/generate.py
python ma893/make-test.py
gofmt -w ma893/src/{zeros3.go,ma893_native_test.go,ma893_pred_test.go}
(cd ma893/src;go test -short -run '^(TestMA893ExactPredictorRejection|TestMA893NativeSSTPredictedEarlyAbort)$' -count=1 -v -timeout=270s)>ma893/raw/matrix.log 2>&1
