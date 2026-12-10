#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1001/run.exit ] && [ "$(cat ma1001/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1001/run.exit.tmp; mv ma1001/run.exit.tmp ma1001/run.exit' EXIT
test "$(sha256sum ma998/source/zeros3.go | cut -d' ' -f1)" = 3df1d6e6e4f3bab03523c7895947543dbab2db973fd5fdc3858da9843e457db4
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1001/tmp"
sha256sum -c ma992/raw/fixture-pins.txt >ma1001/raw/input-pins.txt
cp ma879/pristine/*_test.go ma1001/src/
cp df6566/pristine/{go.mod,*_test.go} ma1001/src/
python3 ma1001/generate.py
gofmt -w ma1001/src/{zeros3.go,ma1001_test.go}
(cd ma1001/src;go test -short -v -run '^(TestMA1001NativeExecutableBuild|TestMA1001SymbolParity|TestMA1001Parse)$' -count=1 -timeout=260s)>ma1001/raw/matrix.log 2>&1
