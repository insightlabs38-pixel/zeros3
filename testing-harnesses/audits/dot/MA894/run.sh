#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma894/run.exit ] && [ "$(cat ma894/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma894/run.exit.tmp; mv ma894/run.exit.tmp ma894/run.exit' EXIT
test "$(cat ma879/qualify.exit)" = 0
test "$(cat ma883/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma894/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma894/src/
cp ma864/data/wide_{plain,snappy}.sst ma869/data/{curl,nginx}_*_4096.sst ma894/data/
cp ma858/data/{wide_plain,wide_snappy}.parquet ma894/data/
sha256sum ma894/data/* >ma894/raw/fixtures.txt
python ma894/generate.py
python ma894/make-test.py
gofmt -w ma894/src/{zeros3.go,ma894_test.go}
(cd ma894/src;go test -short -run '^TestMA894DF64FixedOfferSSTPeerLatency$' -count=1 -v -timeout=270s)>ma894/raw/matrix.log 2>&1
