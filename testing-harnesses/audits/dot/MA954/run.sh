#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma954/run.exit ] && [ "$(cat ma954/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma954/run.exit.tmp; mv ma954/run.exit.tmp ma954/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
test "$(cat ma949/qualify.exit)" = 0
cat <<'HASHES' | sha256sum -c >ma954/raw/input-pins.txt
3d531799d2cf2cac8e294ec6e3229e07bfca60dc6c783fe69e7712738bef7283  ma808/inputs/git.tar.gz
ad5dfe0d9a5999494c445b9bc3271d84160950bb1790cf892fb132f563d036b6  ma808/inputs/libarchive.tar.gz
HASHES
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma954/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma954/src/
python ma954/generate.py
python ma954/trace-hook.py ma954
gofmt -w ma954/src/{zeros3.go,ma954_test.go}
(cd ma954/src;go test -short -run '^TestMA954StoredRange$' -count=1 -v -timeout=240s)>ma954/raw/matrix.log 2>&1
