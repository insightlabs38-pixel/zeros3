#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma972/run.exit ] && [ "$(cat ma972/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma972/run.exit.tmp; mv ma972/run.exit.tmp ma972/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
sha256sum -c ma967/raw/fixtures.sha >ma972/raw/input-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma972/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma972/src/
python3 ma972/generate.py
gofmt -w ma972/src/{zeros3.go,ma972_test.go}
(cd ma972/src;go test -short -run '^(TestMA972SQLiteRange|TestMA972BoundedFinish)$' -count=1 -v -timeout=220s)>ma972/raw/matrix.log 2>&1
