#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma895/raw/holdout-rest.exit ] && [ "$(cat ma895/raw/holdout-rest.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma895/raw/holdout-rest.exit.tmp; mv ma895/raw/holdout-rest.exit.tmp ma895/raw/holdout-rest.exit' EXIT
test "$(grep -c '^    --- PASS:' ma895/raw/matrix.log)" = 4
test "$(grep -c 'wrong gate coverage' ma895/raw/matrix.log)" = 2
grep -q "PASS: TestMA895NativeSSTPredictorGate/dense_early" ma895/raw/holdout.log
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma895/tmp"
cp ma869/data/{curl_curl-8_17_0_16384,jq_jq-1.8.1_4096,nginx_release-1.29.4_4096}.sst ma895/data/
sha256sum ma895/data/* >ma895/raw/all-fixtures.txt
python ma895/make-test.py
gofmt -w ma895/src/ma895_test.go
(cd ma895/src;go test -short -run '^TestMA895NativeSSTPredictorGate$/(dense_delayed|curl_curl-8_17_0_16384|jq_jq-1.8.1_4096|nginx_release-1.29.4_4096)$' -count=1 -v -timeout=210s)>ma895/raw/holdout-rest.log 2>&1
