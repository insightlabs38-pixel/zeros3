#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma885/run.exit ] && [ "$(cat ma885/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma885/run.exit.tmp; mv ma885/run.exit.tmp ma885/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma885/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma885/src/
cp ma869/data/{curl_curl-8_15_0,jq_jq-1.7,nginx_release-1.28.0}_16384.sst ma885/data/
if [ ! -s ma885/data/dense_early.sst ]||[ ! -s ma885/data/dense_delayed.sst ];then
 bash ma885/acquire-rocks.sh >ma885/raw/acquire.log
 PYTHONPATH="$PWD/ma885/tmp/rocks-fixture-tool" python ma885/fixturegen.py >ma885/raw/generated.txt 2>&1
 rm -r -- ma885/tmp/rocks-fixture-tool
 rm -- ma885/tmp/rocksdict-0.3.28-cp312-cp312-manylinux_2_28_x86_64.whl ma885/tmp/rocksdict.json
fi
sha256sum ma885/data/*.sst >ma885/raw/fixtures.txt
python ma885/generate.py
python ma885/make-test.py
gofmt -w ma885/src/{zeros3.go,ma885_test.go}
(cd ma885/src;go test -short -run '^TestMA885NativeSSTEarlyAndDelayedRestart$' -count=1 -v -timeout=240s)>ma885/raw/matrix.log 2>&1
