#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma927/run.exit ] && [ "$(cat ma927/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma927/run.exit.tmp; mv ma927/run.exit.tmp ma927/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma927/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma927/src/
cp ma879/pristine/zeros3.go ma927/src/
gofmt -w ma927/src/{zeros3.go,ma927_test.go}
(cd ma927/src;go test -short -run '^TestMA927CARReadLayout$' -count=1 -v -timeout=240s)>ma927/raw/matrix.log 2>&1
