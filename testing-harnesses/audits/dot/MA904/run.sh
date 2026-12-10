#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma904/run.exit ] && [ "$(cat ma904/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma904/run.exit.tmp; mv ma904/run.exit.tmp ma904/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma904/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma904/src/
cp ma899/data/{ordinary4k,overflow16k,overflow64k}.db ma904/data/
if [ ! -s ma904/data/plain16k.db ]||[ ! -s ma904/data/plain64k.db ];then python ma904/fixturegen.py >ma904/raw/generated.log;fi
sha256sum ma904/data/*.db >ma904/raw/fixtures.txt
python ma904/generate.py
python ma904/make-test.py
gofmt -w ma904/src/{zeros3.go,ma904_test.go}
(cd ma904/src;go test -short -run '^TestMA904NativeSQLiteLongGate$' -count=1 -v -timeout=240s)>ma904/raw/matrix.log 2>&1
