#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma899/run.exit ] && [ "$(cat ma899/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma899/run.exit.tmp; mv ma899/run.exit.tmp ma899/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma899/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma899/src/
if [ "$(find ma899/data -maxdepth 1 -type f -name '*.db' |wc -l)" != 4 ];then python ma899/fixturegen.py >ma899/raw/fixtures.txt;fi
python ma899/generate.py
gofmt -w ma899/src/{zeros3.go,ma899_test.go}
(cd ma899/src;go test -short -run '^TestMA899SignedSQLiteBodyOnly$' -count=1 -v -timeout=240s)>ma899/raw/matrix.log 2>&1
