#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma999/run.exit ] && [ "$(cat ma999/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma999/run.exit.tmp; mv ma999/run.exit.tmp ma999/run.exit' EXIT
test "$(cat ma997/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma999/tmp"
sha256sum -c ma992/raw/fixture-pins.txt >ma999/raw/input-pins.txt
cp ma879/pristine/*_test.go ma999/src/
cp df6566/pristine/{go.mod,*_test.go} ma999/src/
sed -i 's/t2.units, t2.hashes = m, units/t2.units = m/' ma999/src/zeros3_b9_test.go
cp ma997/src/ma997_test.go ma999/src/
python3 ma999/generate.py
gofmt -w ma999/src/{zeros3.go,ma999_test.go}
(cd ma999/src;go test -short -run '^TestMA999CompactResidency$' -count=1 -v -timeout=300s)>ma999/raw/matrix.log 2>&1
