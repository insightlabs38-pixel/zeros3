#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock; flock -w 1200 9
if [ -f ma867/run.exit ] && [ "$(cat ma867/run.exit)" = 0 ]; then exit 0; fi
trap 'r=$?; echo "$r" >ma867/run.exit.tmp; mv ma867/run.exit.tmp ma867/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma867/tmp"
cp df63/go.mod df63/*_test.go ma867/src/
[ -e ma867/src/testing-harnesses ] || ln -s ../../df63/testing-harnesses ma867/src/
cp ma864/data/{rocksdb_lz4hc_small,wide_plain,wide_snappy}.sst ma867/data/
sha256sum ma867/data/*.sst >ma867/raw/fixtures.txt
python ma867/generate.py
python ma867/make-test.py
gofmt -w ma867/src/{zeros3.go,ma867_test.go}
(cd ma867/src; go test -short -run '^TestMA867NativeWideSSTWholeCost$' -count=1 -v -timeout=200s)>ma867/raw/matrix.log 2>&1
