#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1039/run.exit ] && [ "$(cat ma1039/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1039/run.exit.tmp; mv ma1039/run.exit.tmp ma1039/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1039/tmp"
cp df6566/pristine/go.mod ma1039/src/
cp ma1039/receipt_test.go ma1039/src/ma1039_test.go
python3 ma1039/generate.py
gofmt -w ma1039/src/*.go
sha256sum ma808/inputs/{libarchive,git}.tar.gz >ma1039/raw/input-pins.txt
(cd ma1039/src;go test -short -v -run '^TestMA1039Records$' -bench '^BenchmarkMA1039$' -benchtime=95ms -count=3 -timeout=240s)>ma1039/raw/matrix.log 2>&1
