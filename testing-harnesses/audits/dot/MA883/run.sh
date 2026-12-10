#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock; flock -w 1200 9
if [ -f ma883/run.exit ] && [ "$(cat ma883/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma883/run.exit.tmp; mv ma883/run.exit.tmp ma883/run.exit' EXIT
test "$(cat ma866/qualify.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma883/tmp"
cp df63/go.mod df63/*_test.go ma883/src/
[ -e ma883/src/testing-harnesses ] || ln -s ../../df63/testing-harnesses ma883/src/
cp ma864/data/wide_{plain,snappy}.sst ma869/data/{curl,nginx}_*_4096.sst ma883/data/
sha256sum ma883/data/*.sst >ma883/raw/fixtures.txt
python ma883/generate.py
python ma883/make-test.py
gofmt -w ma883/src/{zeros3.go,ma883_test.go}
(cd ma883/src;go test -short -run '^TestMA883NativeSSTStreakResidency$' -count=1 -v -timeout=300s)>ma883/raw/matrix.log 2>&1
