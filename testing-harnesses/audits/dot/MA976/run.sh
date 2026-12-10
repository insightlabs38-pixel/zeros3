#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma976/run.exit ] && [ "$(cat ma976/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma976/run.exit.tmp; mv ma976/run.exit.tmp ma976/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
sha256sum -c ma967/raw/fixtures.sha >ma976/raw/input-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma976/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma976/src/
python3 ma976/generate.py
gofmt -w ma976/src/{zeros3.go,ma976_test.go}
(cd ma976/src;go test -short -run '^TestMA976SQLiteRange$' -count=1 -v -timeout=220s)>ma976/raw/matrix.log 2>&1
