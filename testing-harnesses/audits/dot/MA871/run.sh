#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock; flock -w 1200 9
if [ -f ma871/run.exit ] && [ "$(cat ma871/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma871/run.exit.tmp; mv ma871/run.exit.tmp ma871/run.exit' EXIT
test "$(cat ma866/qualify.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma871/tmp"
cp df63/go.mod df63/*_test.go ma871/src/
[ -e ma871/src/testing-harnesses ] || ln -s ../../df63/testing-harnesses ma871/src/
cp ma864/data/wide_{plain,snappy}.sst ma869/data/{curl,nginx}_*_4096.sst ma871/data/
sha256sum ma871/data/*.sst >ma871/raw/fixtures.txt
python ma871/generate.py
gofmt -w ma871/src/{zeros3.go,ma871_test.go}
(cd ma871/src;go test -short -run '^TestMA871NativeSSTPlanResidency$' -count=1 -v -timeout=230s)>ma871/raw/matrix.log 2>&1
