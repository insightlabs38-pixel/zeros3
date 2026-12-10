#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma896/run.exit ] && [ "$(cat ma896/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma896/run.exit.tmp; mv ma896/run.exit.tmp ma896/run.exit' EXIT
test "$(cat ma879/qualify.exit)" = 0
test "$(cat ma883/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma896/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma896/src/
cp ma864/data/wide_{plain,snappy}.sst ma869/data/{curl,nginx}_*_4096.sst ma896/data/
cp ma858/data/{wide_plain,wide_snappy}.parquet ma896/data/
sha256sum ma896/data/* >ma896/raw/fixtures.txt
python ma896/generate.py
python ma896/make-test.py
gofmt -w ma896/src/{zeros3.go,ma896_test.go}
(cd ma896/src;go test -short -run '^TestMA896DF64DemandAdmission$' -count=1 -v -timeout=270s)>ma896/raw/matrix.log 2>&1
