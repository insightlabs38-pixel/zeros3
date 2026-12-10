#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma900/run.exit ] && [ "$(cat ma900/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma900/run.exit.tmp; mv ma900/run.exit.tmp ma900/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma900/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma900/src/
if [ "$(find ma900/data -maxdepth 1 -type f -name '*.db' |wc -l)" != 3 ];then python ma900/fixturegen.py >ma900/raw/fixtures.txt;fi
python ma900/generate.py
python ma900/make-test.py
gofmt -w ma900/src/{zeros3.go,ma900_test.go}
(cd ma900/src;go test -short -run '^TestMA900SignedSQLiteRoster$' -count=1 -v -timeout=240s)>ma900/raw/matrix.log 2>&1
