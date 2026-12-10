#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock; flock -w 1200 9
if [ -f ma874/run.exit ] && [ "$(cat ma874/run.exit)" = 0 ]; then exit 0; fi
trap 'r=$?; echo "$r" >ma874/run.exit.tmp; mv ma874/run.exit.tmp ma874/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma874/tmp"
cp df63/go.mod df63/*_test.go ma874/src/
[ -e ma874/src/testing-harnesses ] || ln -s ../../df63/testing-harnesses ma874/src/
cp ma864/data/{rocksdb_lz4hc_small,wide_plain,wide_snappy}.sst ma874/data/
sha256sum ma874/data/*.sst >ma874/raw/fixtures.txt
python ma874/generate.py
gofmt -w ma874/src/{zeros3.go,ma874_test.go}
(cd ma874/src; go test -short -run '^TestMA874NativeWholeAndRangePlainBorrow$' -count=1 -v -timeout=200s)>ma874/raw/matrix.log 2>&1
