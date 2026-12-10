#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1037/run.exit ] && [ "$(cat ma1037/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1037/run.exit.tmp; mv ma1037/run.exit.tmp ma1037/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1037/tmp"
cp df6566/pristine/{go.mod,zeros3.go} ma1037/src/
cp ma1037/{stream_test.go,receipt_test.go} ma1037/src/
sha256sum ma808/inputs/{libarchive,git}.tar.gz >ma1037/raw/input-pins.txt
gofmt -w ma1037/src/*test.go
(cd ma1037/src;go test -short -v -run '^TestMA1037(Exact|Memory)$' -bench '^BenchmarkMA1037File$' -benchtime=120ms -count=3 -timeout=180s)>ma1037/raw/matrix.log 2>&1
(cd ma1037/src;go test -race -short -v -run '^TestMA1037Exact$' -count=1 -timeout=150s)>ma1037/raw/race.log 2>&1
