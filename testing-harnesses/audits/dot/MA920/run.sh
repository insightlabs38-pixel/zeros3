#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma920/run.exit ] && [ "$(cat ma920/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma920/run.exit.tmp; mv ma920/run.exit.tmp ma920/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
test "$(cat ma919/qualify.exit)" = 0
cat <<'HASHES' | sha256sum -c >ma920/raw/input-pins.txt
fce60dc771129b50010a91efc575657550a83ce6b81eb4a77c4ebd0af44582c3  ma849/archives/curl-8_15_0.tar.gz
HASHES
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma920/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma920/src/
python ma920/generate.py
gofmt -w ma920/src/{zeros3.go,ma920_test.go}
(cd ma920/src;go test -short -run '^TestMA920NativeCAR$' -count=1 -v -timeout=240s)>ma920/raw/matrix.log 2>&1
