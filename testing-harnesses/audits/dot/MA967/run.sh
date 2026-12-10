#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma967/run.exit ] && [ "$(cat ma967/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma967/run.exit.tmp; mv ma967/run.exit.tmp ma967/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
if [ ! -f ma967/raw/fixtures.sha ];then
  python3 ma967/fixtures.py >ma967/raw/fixtures.pending
  sha256sum ma967/data/*.db >ma967/raw/fixtures.sha.pending
  mv ma967/raw/fixtures.pending ma967/raw/fixtures.log
  mv ma967/raw/fixtures.sha.pending ma967/raw/fixtures.sha
fi
sha256sum -c ma967/raw/fixtures.sha >ma967/raw/input-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma967/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma967/src/
python3 ma967/generate.py
gofmt -w ma967/src/{zeros3.go,ma967_test.go}
(cd ma967/src;go test -short -run '^TestMA967SQLiteRange$' -count=1 -v -timeout=220s)>ma967/raw/matrix.log 2>&1
