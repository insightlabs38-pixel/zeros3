#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock; flock -w 1200 9
if [ -f ma876/run.exit ] && [ "$(cat ma876/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma876/run.exit.tmp; mv ma876/run.exit.tmp ma876/run.exit' EXIT
test "$(cat ma866/qualify.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma876/tmp"
cp df63/go.mod df63/*_test.go ma876/src/
[ -e ma876/src/testing-harnesses ] || ln -s ../../df63/testing-harnesses ma876/src/
cp ma864/data/wide_{plain,snappy}.sst ma869/data/{curl,nginx}_*_4096.sst ma876/data/
sha256sum ma876/data/*.sst >ma876/raw/fixtures.txt
python ma876/generate.py
python ma876/make-test.py
gofmt -w ma876/src/{zeros3.go,ma876_test.go}
(cd ma876/src;go test -short -run '^TestMA876NativeSSTSpareOnlyResidency$' -count=1 -v -timeout=300s)>ma876/raw/matrix.log 2>&1
