#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma906/run.exit ] && [ "$(cat ma906/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma906/run.exit.tmp; mv ma906/run.exit.tmp ma906/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma906/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma906/src/
python ma906/generate.py
gofmt -w ma906/src/{zeros3.go,ma906_test.go}
(cd ma906/src;go test -short -run '^TestMA906NativeCARIndex$' -count=1 -v -timeout=240s)>ma906/raw/matrix.log 2>&1
