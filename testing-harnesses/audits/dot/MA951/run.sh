#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma951/run.exit ] && [ "$(cat ma951/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma951/run.exit.tmp; mv ma951/run.exit.tmp ma951/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
cat <<'HASHES' | sha256sum -c >ma951/raw/input-pins.txt
56efa60f3b46f3aac3698ae359bf57fd4cd57df5972650c1d304584f34f36310  ma849/archives/curl-8_17_0.tar.gz
HASHES
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma951/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma951/src/
python ma951/generate.py
gofmt -w ma951/src/{zeros3.go,ma951_test.go}
(cd ma951/src;go test -short -run '^TestMA951ZipRetainedBudget$' -count=1 -v -timeout=240s)>ma951/raw/matrix.log 2>&1
