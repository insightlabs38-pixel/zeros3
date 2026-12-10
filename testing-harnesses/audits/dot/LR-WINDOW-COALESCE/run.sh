#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f lr-window-coalesce/run.exit ] && [ "$(cat lr-window-coalesce/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >lr-window-coalesce/run.exit.tmp; mv lr-window-coalesce/run.exit.tmp lr-window-coalesce/run.exit' EXIT
test "$(cat ma1003/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr-window-coalesce/tmp"
sha256sum -c ma990/raw/fixture-pins.txt >lr-window-coalesce/raw/input-pins.txt
cp ma879/pristine/*_test.go lr-window-coalesce/src/
cp df6566/pristine/{go.mod,*_test.go} lr-window-coalesce/src/
cp ma1003/src/{zeros3.go,ma1003_test.go} lr-window-coalesce/src/
gofmt -w lr-window-coalesce/src/lr_window_test.go
(cd lr-window-coalesce/src;go test -short -v -run '^TestLRWindowCoalesce$' -count=1 -timeout=300s)>lr-window-coalesce/raw/matrix.log 2>&1
