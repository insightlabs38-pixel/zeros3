#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f lr402/run.exit ] && [ "$(cat lr402/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >lr402/run.exit.tmp; mv lr402/run.exit.tmp lr402/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr402/tmp"
cp df6566/pristine/{go.mod,zeros3.go} lr402/src/
cp lr402/receipt_test.go lr402/src/lr402_test.go
gofmt -w lr402/src/lr402_test.go
sha256sum ma849/archives/{jq-1.8.1.tar.gz,release-1.26.3.tar.gz,release-1.29.4.tar.gz,curl-8_15_0.tar.gz,curl-8_17_0.tar.gz} >lr402/raw/input-pins.txt
(cd lr402/src;go test -short -v -run '^TestLR402Locality$' -count=1 -timeout=210s)>lr402/raw/matrix.log 2>&1
