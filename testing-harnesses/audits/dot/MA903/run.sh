#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma903/run.exit ] && [ "$(cat ma903/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma903/run.exit.tmp; mv ma903/run.exit.tmp ma903/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma903/tmp"
cp ma879/pristine/{go.mod,zeros3.go,*_test.go} ma903/src/
if [ "$(find ma903/data -name '*.db' -type f|wc -l)" != 56 ];then python ma903/fixturegen.py >ma903/raw/fixtures.txt;fi
gofmt -w ma903/src/ma903_test.go
(cd ma903/src;go test -short -run '^TestMA903SQLitePageOneHistoryPrice$' -count=1 -v -timeout=240s)>ma903/raw/matrix.log 2>&1
