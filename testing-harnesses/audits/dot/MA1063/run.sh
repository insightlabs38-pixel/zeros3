#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1063/run.exit ] && [ "$(cat ma1063/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1063/run.exit.tmp; mv ma1063/run.exit.tmp ma1063/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
(cd lr403;sha256sum -c raw/input-pins.txt)
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1063/tmp"
cp df6566/pristine/go.mod ma1063/src/
cp ma1063/receipt_test.go ma1063/src/ma1063_test.go
python3 ma1063/generate.py
gofmt -w ma1063/src/*.go
(cd ma1063/src;go test -short -v -run '^TestMA1063(NarrowWindow|RealZN7)$' -count=1 -timeout=250s)>ma1063/raw/matrix.log 2>&1
