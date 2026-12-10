#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma991/run.exit ] && [ "$(cat ma991/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma991/run.exit.tmp; mv ma991/run.exit.tmp ma991/run.exit' EXIT
test "$(cat lr-sqlite-fanout/run.exit)" = 0
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
sha256sum -c ma982/raw/input-pins.txt ma967/raw/fixtures.sha >ma991/raw/input-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma991/tmp"
cp ma879/pristine/*_test.go ma991/src/
cp df6566/pristine/{go.mod,*_test.go} ma991/src/
python3 ma991/generate.py
gofmt -w ma991/src/{zeros3.go,ma991_test.go}
(cd ma991/src;go test -short -run '^TestMA991SQLiteFanoutSigned$' -count=1 -v -timeout=220s)>ma991/raw/matrix.log 2>&1
