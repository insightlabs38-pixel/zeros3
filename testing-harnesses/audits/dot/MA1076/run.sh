#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1076/run.exit ] && [ "$(cat ma1076/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r">ma1076/run.exit.tmp;mv ma1076/run.exit.tmp ma1076/run.exit' EXIT
test "$(cat ma1071/run.exit)" = 0
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1076/tmp"
cp ma879/pristine/*_test.go ma1076/src/
cp df6566/pristine/{go.mod,*_test.go} ma1076/src/
cp ma1071/receipt_test.go ma1076/src/ma1071_test.go
cp ma1076/receipt_test.go ma1076/src/ma1076_test.go
python3 ma1076/generate.py
gofmt -w ma1076/src/{zeros3,ma1071_test,ma1076_test}.go
(cd ma1076/src;go test -short -v -run '^TestMA1076(MixedValidProducers|NativeArchive)$' -count=1 -timeout=230s)>ma1076/raw/matrix.log 2>&1
