#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1006/run.exit ] && [ "$(cat ma1006/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1006/run.exit.tmp; mv ma1006/run.exit.tmp ma1006/run.exit' EXIT
test "$(cat ma999/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1006/tmp"
sha256sum -c ma992/raw/fixture-pins.txt >ma1006/raw/input-pins.txt
cp ma879/pristine/*_test.go ma1006/src/
cp df6566/pristine/{go.mod,*_test.go} ma1006/src/
sed -i 's/t2.units, t2.hashes = m, units/t2.units = m/' ma1006/src/zeros3_b9_test.go
python3 ma1006/generate.py
gofmt -w ma1006/src/{zeros3.go,ma997_test.go,ma999_test.go}
(cd ma1006/src;go test -short -run '^TestMA1006CompactOccupancy$' -count=1 -v -timeout=270s)>ma1006/raw/matrix.log 2>&1
