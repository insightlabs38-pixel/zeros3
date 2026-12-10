#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma945/run.exit ] && [ "$(cat ma945/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma945/run.exit.tmp; mv ma945/run.exit.tmp ma945/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
cat <<'HASHES' | sha256sum -c >ma945/raw/input-pins.txt
891f229358f2adb18f39d9aed73d4a6de75fd14dc1c9bcbddfe8b2796f9afab3  ma849/archives/curl-8_10_1.tar.gz
0eada60cd74e19eda887d822c8f6f2e22b18e4babbe0b2856b9210bb7067e1b4  ma849/archives/release-1.28.0.tar.gz
HASHES
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma945/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma945/src/
python ma945/generate.py
gofmt -w ma945/src/{zeros3.go,ma945_test.go}
(cd ma945/src;go test -short -run '^TestMA945StoredRange$' -count=1 -v -timeout=240s)>ma945/raw/matrix.log 2>&1
