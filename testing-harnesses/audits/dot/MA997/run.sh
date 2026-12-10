#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma997/run.exit ] && [ "$(cat ma997/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma997/run.exit.tmp; mv ma997/run.exit.tmp ma997/run.exit' EXIT
test "$(sha256sum ma994/source/zeros3.go | cut -d' ' -f1)" = 7d5761c671ddbc62144b20d2ead82c06a1b618ae8b877f9ec07dbe70a70af6a8
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma997/tmp"
sha256sum -c ma990/raw/fixture-pins.txt >ma997/raw/input-pins.txt
cp ma879/pristine/*_test.go ma997/src/
cp df6566/pristine/{go.mod,*_test.go} ma997/src/
sed -i 's/t2.units, t2.hashes = m, units/t2.units = m/' ma997/src/zeros3_b9_test.go
python3 ma997/generate.py
gofmt -w ma997/src/{zeros3.go,ma997_test.go}
(cd ma997/src;go test -short -run '^TestMA997(ExecutableReplay|NarrowFallback)$' -count=1 -v -timeout=270s)>ma997/raw/matrix.log 2>&1
