#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock; flock -w 1200 9
if [ -f ma881/run.exit ] && [ "$(cat ma881/run.exit)" = 0 ]; then exit 0; fi
trap 'r=$?; echo "$r" >ma881/run.exit.tmp; mv ma881/run.exit.tmp ma881/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma881/tmp"
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
cp ma879/pristine/go.mod ma879/pristine/*_test.go ma881/src/
[ -e ma881/src/testing-harnesses ] || ln -s ../../df63/testing-harnesses ma881/src/
cp ma864/data/{rocksdb_lz4hc_small,wide_plain,wide_snappy}.sst ma881/data/
cp ma869/data/curl_curl-8_15_0_4096.sst ma881/data/
sha256sum ma881/data/*.sst >ma881/raw/fixtures.txt
python ma881/generate.py
python ma881/make-test.py
gofmt -w ma881/src/{zeros3.go,ma881_test.go}
(cd ma881/src; go test -short -run '^TestMA881NativeSSTFramingWithoutKeyCopies$' -count=1 -v -timeout=200s)>ma881/raw/matrix.log 2>&1
