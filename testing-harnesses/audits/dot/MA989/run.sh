#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma989/run.exit ] && [ "$(cat ma989/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma989/run.exit.tmp; mv ma989/run.exit.tmp ma989/run.exit' EXIT
test "$(cat lr-sqlite-fanout/run.exit)" = 0
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
sha256sum -c lr-sqlite-fanout/raw/input-pins.txt >ma989/raw/input-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma989/tmp"
cp ma879/pristine/*_test.go ma989/src/
cp df6566/pristine/{go.mod,*_test.go} ma989/src/
python3 ma989/generate.py
gofmt -w ma989/src/{zeros3.go,ma989_test.go}
(cd ma989/src;go test -short -run '^TestMA989SQLiteFanoutSigned$' -count=1 -v -timeout=220s)>ma989/raw/matrix.log 2>&1
