#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f lr-sqlite-fanout/run.exit ] && [ "$(cat lr-sqlite-fanout/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >lr-sqlite-fanout/run.exit.tmp; mv lr-sqlite-fanout/run.exit.tmp lr-sqlite-fanout/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
sha256sum lr-sqlite-relocation/data/{512,4096}/*.db >lr-sqlite-fanout/raw/input-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr-sqlite-fanout/tmp"
cp df6566/pristine/go.mod lr-sqlite-fanout/src/
python3 lr-sqlite-fanout/generate.py
gofmt -w lr-sqlite-fanout/src/{zeros3.go,lrsqlitefan_test.go}
(cd lr-sqlite-fanout/src;go test -short -run '^TestLRSQLiteFanout$' -count=1 -v -timeout=180s)>lr-sqlite-fanout/raw/matrix.log 2>&1
