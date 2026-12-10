#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma918/run.exit ] && [ "$(cat ma918/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma918/run.exit.tmp; mv ma918/run.exit.tmp ma918/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma918/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma918/src/
test "$(cat ma907/qualify.exit)" = 0
python ma918/generate.py
gofmt -w ma918/src/{zeros3.go,ma918_test.go}
(cd ma918/src;go test -short -run '^TestMA918(CARCacheMemory|ChargeOnceAndOnlyForOwner)$' -count=1 -v -timeout=240s)>ma918/raw/matrix.log 2>&1
