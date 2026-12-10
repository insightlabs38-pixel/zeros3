#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1047/run.exit ] && [ "$(cat ma1047/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1047/run.exit.tmp; mv ma1047/run.exit.tmp ma1047/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1047/tmp"
cp df6566/pristine/go.mod ma1047/src/
python3 ma1047/generate.py
gofmt -w ma1047/src/*.go
sha256sum ma808/inputs/git.tar.gz >ma1047/raw/input-pins.txt
(cd ma1047/src;go test -short -v -run '^TestMA1047Exact$' -bench '^BenchmarkMA1047$' -benchtime=120ms -count=3 -timeout=195s)>ma1047/raw/matrix.log 2>&1
