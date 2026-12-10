#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1072/run.exit ] && [ "$(cat ma1072/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1072/run.exit.tmp; mv ma1072/run.exit.tmp ma1072/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1072/tmp"
cp df6566/pristine/{go.mod,zeros3.go} ma1072/src/
cp ma1072/receipt_test.go ma1072/src/ma1072_test.go
python3 ma1072/generate.py
gofmt -w ma1072/src/*test.go
sha256sum ma808/inputs/{libarchive,git}.tar.gz >ma1072/raw/input-pins.txt
(cd ma1072/src;go test -short -v -run '^TestMA1072AllRecipesExact$' -bench '^BenchmarkMA1072$' -benchtime=80ms -count=2 -timeout=240s)>ma1072/raw/matrix.log 2>&1
