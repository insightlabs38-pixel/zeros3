#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f lr-bitpatch-granularity/run.exit ] && [ "$(cat lr-bitpatch-granularity/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >lr-bitpatch-granularity/run.exit.tmp; mv lr-bitpatch-granularity/run.exit.tmp lr-bitpatch-granularity/run.exit' EXIT
test "$(cat ma1009/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr-bitpatch-granularity/tmp"
sha256sum ma849/archives/{jq-1.7.tar.gz,jq-1.8.1.tar.gz,release-1.26.3.tar.gz,release-1.29.4.tar.gz,curl-8_10_1.tar.gz,curl-8_17_0.tar.gz} >lr-bitpatch-granularity/raw/input-pins.txt
cp ma879/pristine/*_test.go lr-bitpatch-granularity/src/
cp df6566/pristine/{go.mod,*_test.go} lr-bitpatch-granularity/src/
cp ma1009/src/{zeros3.go,ma1009_test.go} lr-bitpatch-granularity/src/
gofmt -w lr-bitpatch-granularity/src/lr_bit_granularity_test.go
(cd lr-bitpatch-granularity/src;go test -short -v -run '^TestLRBitPatchGranularity$' -count=1 -timeout=300s)>lr-bitpatch-granularity/raw/matrix.log 2>&1
