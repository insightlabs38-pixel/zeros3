#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1080/run.exit ] && [ "$(cat ma1080/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r">ma1080/run.exit.tmp;mv ma1080/run.exit.tmp ma1080/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1080/tmp"
sha256sum -c ma1080/raw/input-pins.txt
cp df6566/pristine/go.mod ma1080/src/
cp ma1080/receipt_test.go ma1080/src/ma1080_test.go
python3 ma1080/generate.py
sed -i 's/mustOK(t,/ma1080MustOK(t,/g' ma1080/src/ma1080_test.go
printf '\nfunc ma1080MustOK(t *testing.T,e error){t.Helper();if e!=nil{t.Fatal(e)}}\n' >>ma1080/src/ma1080_test.go
gofmt -w ma1080/src/{zeros3,ma1080_test}.go
(cd ma1080/src;go test -short -v -run '^TestMA1080ActualStripesAndV2$' -bench '^BenchmarkMA1080Transpose$' -benchtime=65ms -count=2 -timeout=160s)>ma1080/raw/native.log 2>&1
