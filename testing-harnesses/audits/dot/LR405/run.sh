#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f lr405/run.exit ] && [ "$(cat lr405/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >lr405/run.exit.tmp; mv lr405/run.exit.tmp lr405/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
(cd lr403;sha256sum -c raw/input-pins.txt)
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr405/tmp"
cp df6566/pristine/{go.mod,zeros3.go} lr405/src/
cp lr405/receipt_test.go lr405/src/lr405_test.go
python3 lr405/generate.py
gofmt -w lr405/src/*test.go
(cd lr405/src;go test -short -v -run '^TestLR405ExactExponentBooks$' -count=1 -timeout=170s)>lr405/raw/matrix.log 2>&1
