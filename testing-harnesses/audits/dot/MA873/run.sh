#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock; flock -w 1200 9
if [ -f ma873/run.exit ] && [ "$(cat ma873/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma873/run.exit.tmp; mv ma873/run.exit.tmp ma873/run.exit' EXIT
test "$(cat ma868/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma873/tmp"
cp df63/go.mod df63/*_test.go ma873/src/
[ -e ma873/src/testing-harnesses ] || ln -s ../../df63/testing-harnesses ma873/src/
cp ma869/data/{curl_curl-8_15_0,jq_jq-1.7,nginx_release-1.28.0}_{4096,16384}.sst ma873/data/
sha256sum ma873/data/*.sst >ma873/raw/fixtures.txt
python ma873/generate.py
python ma873/make-test.py
gofmt -w ma873/src/{zeros3.go,ma873_test.go}
(cd ma873/src; go test -short -run '^TestMA873NativeSSTHeadHoldout$' -count=1 -v -timeout=200s)>ma873/raw/matrix.log 2>&1
