#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma891/run.exit ] && [ "$(cat ma891/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma891/run.exit.tmp; mv ma891/run.exit.tmp ma891/run.exit' EXIT
test "$(cat ma879/qualify.exit)" = 0
test "$(cat ma883/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma891/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma891/src/
cp ma864/data/wide_{plain,snappy}.sst ma869/data/{curl,nginx}_*_4096.sst ma891/data/
cp ma858/data/{wide_plain,wide_snappy}.parquet ma891/data/
sha256sum ma891/data/* >ma891/raw/fixtures.txt
python ma891/generate.py
python ma891/make-test.py
gofmt -w ma891/src/{zeros3.go,ma891_test.go}
(cd ma891/src;go test -short -run '^TestMA891DF64SignedSSTPeerLatency$' -count=1 -v -timeout=270s)>ma891/raw/matrix.log 2>&1
