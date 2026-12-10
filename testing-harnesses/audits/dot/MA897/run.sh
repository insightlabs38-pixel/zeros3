#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma897/run.exit ] && [ "$(cat ma897/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma897/run.exit.tmp; mv ma897/run.exit.tmp ma897/run.exit' EXIT
test "$(cat ma887/qualify.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma897/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma897/src/
if [ "$(find ma897/data -maxdepth 1 -type f -name '*.db' |wc -l)" != 4 ];then python ma897/fixturegen.py >ma897/raw/fixtures.txt;fi
python ma897/generate.py
gofmt -w ma897/src/{zeros3.go,ma897_test.go}
(cd ma897/src;go test -short -run '^TestMA897SQLiteNativeRangeProjection$' -count=1 -v -timeout=240s)>ma897/raw/matrix.log 2>&1
