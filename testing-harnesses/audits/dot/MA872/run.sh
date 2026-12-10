#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock; flock -w 1200 9
if [ -f ma872/run.exit ] && [ "$(cat ma872/run.exit)" = 0 ]; then exit 0; fi
trap 'r=$?; echo "$r" >ma872/run.exit.tmp; mv ma872/run.exit.tmp ma872/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma872/tmp"
cp df63/go.mod df63/*_test.go ma872/src/
[ -e ma872/src/testing-harnesses ] || ln -s ../../df63/testing-harnesses ma872/src/
cp ma864/data/{rocksdb_lz4hc_small,wide_plain,wide_snappy}.sst ma872/data/
sha256sum ma872/data/*.sst >ma872/raw/fixtures.txt
python ma872/generate.py
python ma872/make-test.py
gofmt -w ma872/src/{zeros3.go,ma872_test.go}
(cd ma872/src; go test -short -run '^TestMA872NativeWideSSTStreamingWholeCost$' -count=1 -v -timeout=200s)>ma872/raw/matrix.log 2>&1
