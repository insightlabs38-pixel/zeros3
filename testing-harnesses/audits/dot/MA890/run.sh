#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma890/run.exit ] && [ "$(cat ma890/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma890/run.exit.tmp; mv ma890/run.exit.tmp ma890/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma890/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma890/src/
cp ma864/data/wide_snappy.sst ma869/data/{curl_curl-8_15_0_4096,jq_jq-1.7_16384,nginx_release-1.28.0_16384}.sst ma890/data/
sha256sum ma890/data/*.sst >ma890/raw/fixtures.txt
python ma890/generate.py
gofmt -w ma890/src/{zeros3.go,ma890_test.go}
(cd ma890/src;go test -short -run '^TestMA890SSTFailurePrefixDistribution$' -count=1 -v -timeout=220s)>ma890/raw/matrix.log 2>&1
