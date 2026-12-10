#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock; flock -w 1200 9
if [ -f ma868/run.exit ] && [ "$(cat ma868/run.exit)" = 0 ]; then exit 0; fi
trap 'r=$?; echo "$r" >ma868/run.exit.tmp; mv ma868/run.exit.tmp ma868/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma868/tmp"
test "$(cat ma866/qualify.exit)" = 0
cp df63/go.mod df63/*_test.go ma868/src/
[ -e ma868/src/testing-harnesses ] || ln -s ../../df63/testing-harnesses ma868/src/
cp ma864/data/{pebble-v7,rocksdb_lz4hc_small,wide_plain,wide_snappy}.sst ma868/data/
sha256sum ma868/data/*.sst >ma868/raw/fixtures.txt
python ma868/generate.py
python ma868/make-test.py
gofmt -w ma868/src/{zeros3.go,ma868_test.go}
(cd ma868/src; go test -short -run '^TestMA868NativeWideSSTPreparedRangeCost$' -count=1 -v -timeout=200s)>ma868/raw/matrix.log 2>&1
