#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma884/run.exit ] && [ "$(cat ma884/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma884/run.exit.tmp; mv ma884/run.exit.tmp ma884/run.exit' EXIT
test "$(cat ma879/qualify.exit)" = 0
grep -q 'candidate MA877' ma879/raw/prepare.log
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma884/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma884/src/
cp ma864/data/{wide_plain,wide_snappy,rocksdb_lz4hc_small}.sst ma869/data/{curl_curl-8_15_0_4096,nginx_release-1.28.0_16384}.sst ma884/data/
sha256sum ma884/data/*.sst >ma884/raw/fixtures.txt
python ma884/generate.py
gofmt -w ma884/src/{zeros3.go,ma884_test.go}
(cd ma884/src;go test -short -run '^TestMA884DF64SignedSSTRangeAttribution$' -count=1 -v -timeout=240s)>ma884/raw/matrix.log 2>&1
