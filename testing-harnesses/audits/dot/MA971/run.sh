#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma971/run.exit ] && [ "$(cat ma971/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma971/run.exit.tmp; mv ma971/run.exit.tmp ma971/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
sha256sum -c ma967/raw/fixtures.sha >ma971/raw/input-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma971/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma971/src/
python3 ma971/generate.py
gofmt -w ma971/src/{zeros3.go,ma971_test.go}
(cd ma971/src;go test -short -run '^(TestMA971SQLiteRange|TestMA971ShortStreamProof)$' -count=1 -v -timeout=220s)>ma971/raw/matrix.log 2>&1
