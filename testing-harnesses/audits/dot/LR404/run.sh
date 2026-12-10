#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f lr404/run.exit ] && [ "$(cat lr404/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >lr404/run.exit.tmp; mv lr404/run.exit.tmp lr404/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
(cd lr403; sha256sum -c raw/input-pins.txt)
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr404/tmp"
cp df6566/pristine/{go.mod,zeros3.go} lr404/src/
python3 lr404/generate.py
gofmt -w lr404/src/lr404_test.go
(cd lr404/src;go test -short -v -run '^TestLR404CheckpointWindows$' -count=1 -timeout=180s)>lr404/raw/matrix.log 2>&1
