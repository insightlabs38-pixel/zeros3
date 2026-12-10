#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f lr400/run.exit ] && [ "$(cat lr400/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >lr400/run.exit.tmp; mv lr400/run.exit.tmp lr400/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr400/tmp"
cp df6566/pristine/{go.mod,zeros3.go} lr400/src/
cp lr400/receipt_test.go lr400/src/lr400_test.go
sha256sum ma849/archives/*.gz >lr400/raw/input-pins.txt
gofmt -w lr400/src/lr400_test.go
(cd lr400/src;go test -short -v -run '^TestLR400HistoricalPrior$' -count=1 -timeout=190s)>lr400/raw/matrix.log 2>&1
