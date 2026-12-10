#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma975/run.exit ] && [ "$(cat ma975/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma975/run.exit.tmp; mv ma975/run.exit.tmp ma975/run.exit' EXIT
test "$(cat ma972/run.exit)" = 0
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
python3 ma974/fixtures.py >ma975/raw/fixtures.log
sha256sum ma974/data/*.db >ma975/raw/fixtures.sha
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma975/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma975/src/
python3 ma975/generate.py
gofmt -w ma975/src/{zeros3.go,ma975_test.go}
(cd ma975/src;go test -short -run '^TestMA975SQLiteSigned$' -count=1 -v -timeout=160s)>ma975/raw/matrix.log 2>&1
