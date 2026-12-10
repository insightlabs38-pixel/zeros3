#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma895/run.exit ] && [ "$(cat ma895/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma895/run.exit.tmp; mv ma895/run.exit.tmp ma895/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma895/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma895/src/
cp ma886/data/*.sst ma895/data/
cp ma885/data/dense_{early,delayed}.sst ma895/data/
cp ma869/data/{curl_curl-8_17_0_16384,jq_jq-1.8.1_4096,nginx_release-1.29.4_4096}.sst ma895/data/
sha256sum ma895/data/*.sst >ma895/raw/fixtures.txt
python ma895/generate.py
python ma895/make-test.py
gofmt -w ma895/src/{zeros3.go,ma895_test.go}
(cd ma895/src;go test -short -run '^TestMA895NativeSSTPredictorGate$' -count=1 -v -timeout=270s)>ma895/raw/matrix.log 2>&1
