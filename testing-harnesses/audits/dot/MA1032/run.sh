#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1032/run.exit ] && [ "$(cat ma1032/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1032/run.exit.tmp; mv ma1032/run.exit.tmp ma1032/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1032/tmp"
cp df6566/pristine/{go.mod,zeros3.go} ma1032/src/
cp ma1032/receipt_test.go ma1032/src/ma1032_test.go
python3 ma1032/generate.py
sha256sum ma849/archives/{jq-1.7.tar.gz,jq-1.8.1.tar.gz,release-1.26.3.tar.gz,release-1.29.4.tar.gz,curl-8_15_0.tar.gz,curl-8_17_0.tar.gz} >ma1032/raw/input-pins.txt
gofmt -w ma1032/src/*test.go
(cd ma1032/src;go test -short -v -run '^TestMA1032Exact$' -bench '^BenchmarkMA1032$' -benchtime=90ms -count=4 -timeout=210s)>ma1032/raw/matrix.log 2>&1
