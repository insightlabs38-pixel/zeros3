#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1059/run.exit ] && [ "$(cat ma1059/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1059/run.exit.tmp; mv ma1059/run.exit.tmp ma1059/run.exit' EXIT
test "$(cat ma1057/run.exit)" = 0
(cd lr403;sha256sum -c raw/input-pins.txt)
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1059/tmp"
cp df6566/pristine/go.mod ma1059/src/
cp ma1057/src/ma1057_ref_test.go ma1059/src/
cp ma1059/receipt_test.go ma1059/src/ma1059_test.go
python3 ma1059/generate.py
gofmt -w ma1059/src/*.go
(cd ma1059/src;go test -short -v -run '^TestMA1059RealZN7$' -count=1 -timeout=275s)>ma1059/raw/matrix.log 2>&1
