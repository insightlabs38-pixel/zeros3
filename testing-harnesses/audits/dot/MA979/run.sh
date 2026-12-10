#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma979/run.exit ] && [ "$(cat ma979/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma979/run.exit.tmp; mv ma979/run.exit.tmp ma979/run.exit' EXIT
test "$(cat ma975/run.exit)" = 0
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
python3 ma974/fixtures.py >ma979/raw/fixtures.log
sha256sum ma974/data/*.db >ma979/raw/fixtures.sha
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma979/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma979/src/
python3 ma979/generate.py
gofmt -w ma979/src/{zeros3.go,ma979_test.go}
(cd ma979/src;go test -short -run '^TestMA979SQLiteConcurrent$' -count=1 -v -timeout=160s)>ma979/raw/matrix.log 2>&1
