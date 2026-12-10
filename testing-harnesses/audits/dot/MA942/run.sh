#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma942/run.exit ] && [ "$(cat ma942/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma942/run.exit.tmp; mv ma942/run.exit.tmp ma942/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma942/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma942/src/
test "$(cat ma939/qualify.exit)" = 0
python ma942/generate.py
gofmt -w ma942/src/{zeros3.go,ma942_test.go}
(cd ma942/src;go test -short -run '^TestMA942GitParseWindows$' -count=1 -v -timeout=240s)>ma942/raw/matrix.log 2>&1
