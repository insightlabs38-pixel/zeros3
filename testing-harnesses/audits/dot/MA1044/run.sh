#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1044/run.exit ] && [ "$(cat ma1044/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1044/run.exit.tmp; mv ma1044/run.exit.tmp ma1044/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1044/tmp"
cp df6566/pristine/go.mod ma1044/src/
cp ma1044/receipt_test.go ma1044/src/ma1044_test.go
python3 ma1044/generate.py
gofmt -w ma1044/src/*.go
sha256sum ma808/inputs/git.tar.gz >ma1044/raw/input-pins.txt
(cd ma1044/src;go test -short -v -run '^TestMA1044Exact$' -bench '^BenchmarkMA1044$' -benchtime=110ms -count=3 -timeout=230s)>ma1044/raw/matrix.log 2>&1
