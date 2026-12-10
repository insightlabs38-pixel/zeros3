#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma970/run.exit ] && [ "$(cat ma970/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma970/run.exit.tmp; mv ma970/run.exit.tmp ma970/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
sha256sum -c ma967/raw/fixtures.sha >ma970/raw/input-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma970/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma970/src/
python3 ma970/generate.py
gofmt -w ma970/src/{zeros3.go,ma970_test.go}
(cd ma970/src;go test -short -run '^TestMA970SQLiteRange$' -count=1 -v -timeout=220s)>ma970/raw/matrix.log 2>&1
