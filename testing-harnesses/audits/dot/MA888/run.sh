#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma888/run.exit ] && [ "$(cat ma888/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma888/run.exit.tmp; mv ma888/run.exit.tmp ma888/run.exit' EXIT
test "$(cat ma879/qualify.exit)" = 0
test "$(cat ma883/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma888/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma888/src/
cp ma864/data/wide_{plain,snappy}.sst ma869/data/{curl,nginx}_*_4096.sst ma888/data/
cp ma858/data/{wide_plain,wide_snappy}.parquet ma888/data/
sha256sum ma888/data/* >ma888/raw/fixtures.txt
python ma888/generate.py
gofmt -w ma888/src/{zeros3.go,ma888_test.go}
(cd ma888/src;go test -short -run '^TestMA888DF64MixedFormatSSTCachePressure$' -count=1 -v -timeout=270s)>ma888/raw/matrix.log 2>&1
