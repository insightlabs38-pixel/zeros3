#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1020/run.exit ] && [ "$(cat ma1020/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1020/run.exit.tmp; mv ma1020/run.exit.tmp ma1020/run.exit' EXIT
test "$(cat ma1014/run.exit)" = 0
test "$(cat lr-bitpatch-granularity/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1020/tmp"
sha256sum ma849/archives/{jq-1.7.tar.gz,jq-1.8.1.tar.gz,release-1.26.3.tar.gz,release-1.29.4.tar.gz,curl-8_10_1.tar.gz,curl-8_17_0.tar.gz} >ma1020/raw/input-pins.txt
cp ma1020/src32/ma1020_test.go ma1020/src16/
python3 ma1020/generate.py
for n in 32 16;do
 cp ma879/pristine/*_test.go "ma1020/src$n/"
 cp df6566/pristine/{go.mod,*_test.go} "ma1020/src$n/"
 cp ma1014/src/ma1009_test.go "ma1020/src$n/"
 gofmt -w "ma1020/src$n/zeros3.go" "ma1020/src$n/ma1020_test.go"
 binary="$PWD/ma1020/tmp/bench$n.test"
 (cd "ma1020/src$n";go test -c -o "$binary")>"ma1020/raw/build$n.log" 2>&1
done
for x in 0-32 1-16 2-16 3-32;do
 n="${x#*-}"
 if [ -f "ma1020/raw/$x.ready" ];then continue;fi
 binary="$PWD/ma1020/tmp/bench$n.test"
 (cd "ma1020/src$n";"$binary" -test.short -test.v -test.run '^TestMA1020NativeFrames$' -test.count=1 -test.timeout=180s)>"ma1020/raw/$x.log" 2>&1
 sha256sum "ma1020/raw/$x.log" >"ma1020/raw/$x.ready"
done
