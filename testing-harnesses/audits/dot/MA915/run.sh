#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma915/run.exit ] && [ "$(cat ma915/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma915/run.exit.tmp; mv ma915/run.exit.tmp ma915/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma915/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma915/src/
test "$(cat ma907/qualify.exit)" = 0
cat <<'HASHES' | sha256sum -c >ma915/raw/input-pins.txt
fce60dc771129b50010a91efc575657550a83ce6b81eb4a77c4ebd0af44582c3  ma849/archives/curl-8_15_0.tar.gz
0eada60cd74e19eda887d822c8f6f2e22b18e4babbe0b2856b9210bb7067e1b4  ma849/archives/release-1.28.0.tar.gz
HASHES

python ma915/generate.py
gofmt -w ma915/src/{zeros3.go,ma915_test.go}
(cd ma915/src;go test -short -run '^TestMA915NativeCAR$' -count=1 -v -timeout=240s)>ma915/raw/matrix.log 2>&1
