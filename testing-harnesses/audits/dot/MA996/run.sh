#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma996/run.exit ] && [ "$(cat ma996/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma996/run.exit.tmp; mv ma996/run.exit.tmp ma996/run.exit' EXIT
test "$(sha256sum ma992/source/zeros3.go | cut -d' ' -f1)" = bd92189c1e6c953678f5f218ebb0a1855becf320e1bd721db8716548ab982fa8
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma996/tmp"
sha256sum -c ma992/raw/fixture-pins.txt >ma996/raw/input-pins.txt
cp ma879/pristine/*_test.go ma996/src/
cp df6566/pristine/{go.mod,*_test.go} ma996/src/
python3 ma996/generate.py
gofmt -w ma996/src/{zeros3.go,ma996_test.go}
(cd ma996/src;go test -short -v -run '^(TestMA996NativeExecutableBuild|TestMA996RestartParity)$' -count=1 -timeout=260s)>ma996/raw/matrix.log 2>&1
