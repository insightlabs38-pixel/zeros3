#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma914/run.exit ] && [ "$(cat ma914/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma914/run.exit.tmp; mv ma914/run.exit.tmp ma914/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma914/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma914/src/
test "$(cat ma907/qualify.exit)" = 0
python ma914/generate.py
gofmt -w ma914/src/{zeros3.go,ma914_test.go}
(cd ma914/src;go test -short -run '^TestMA914NativeCAR$' -count=1 -v -timeout=240s)>ma914/raw/matrix.log 2>&1
