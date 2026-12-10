#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock; flock -w 1200 9
if [ -f ma875/run.exit ] && [ "$(cat ma875/run.exit)" = 0 ]; then exit 0; fi
trap 'r=$?; echo "$r" >ma875/run.exit.tmp; mv ma875/run.exit.tmp ma875/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma875/tmp"
cp df63/go.mod df63/*_test.go ma875/src/
[ -e ma875/src/testing-harnesses ] || ln -s ../../df63/testing-harnesses ma875/src/
cp ma864/data/{rocksdb_lz4hc_small,wide_plain,wide_snappy}.sst ma875/data/
cp ma869/data/curl_curl-8_15_0_4096.sst ma875/data/
sha256sum ma875/data/*.sst >ma875/raw/fixtures.txt
python ma875/generate.py
gofmt -w ma875/src/{zeros3.go,ma875_test.go}
(cd ma875/src; go test -short -run '^TestMA875NativeSSTConstructionReusesCheckedMetadata$' -count=1 -v -timeout=200s)>ma875/raw/matrix.log 2>&1
