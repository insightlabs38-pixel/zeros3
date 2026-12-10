#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock; flock -w 1200 9
if [ -f ma880/run.exit ] && [ "$(cat ma880/run.exit)" = 0 ]; then exit 0; fi
trap 'r=$?; echo "$r" >ma880/run.exit.tmp; mv ma880/run.exit.tmp ma880/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma880/tmp"
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
cp ma879/pristine/go.mod ma879/pristine/*_test.go ma880/src/
[ -e ma880/src/testing-harnesses ] || ln -s ../../df63/testing-harnesses ma880/src/
cp ma864/data/{rocksdb_lz4hc_small,wide_plain,wide_snappy}.sst ma880/data/
cp ma869/data/curl_curl-8_15_0_4096.sst ma880/data/
sha256sum ma880/data/*.sst >ma880/raw/fixtures.txt
python ma880/generate.py
python ma880/make-test.py
gofmt -w ma880/src/{zeros3.go,ma880_test.go}
(cd ma880/src; go test -short -run '^TestMA880NativeRestartInferFromCheckedBlocks$' -count=1 -v -timeout=200s)>ma880/raw/matrix.log 2>&1
