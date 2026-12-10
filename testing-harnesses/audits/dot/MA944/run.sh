#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma944/run.exit ] && [ "$(cat ma944/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma944/run.exit.tmp; mv ma944/run.exit.tmp ma944/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
cat <<'HASHES' | sha256sum -c >ma944/raw/input-pins.txt
56efa60f3b46f3aac3698ae359bf57fd4cd57df5972650c1d304584f34f36310  ma849/archives/curl-8_17_0.tar.gz
b9caf1f5f603cef278ecec41e5f83bc577985ac3638ed1cd5dd9acfd88b4882a  ma849/archives/release-1.29.4.tar.gz
HASHES
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma944/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma944/src/
python ma944/generate.py
gofmt -w ma944/src/{zeros3.go,ma944_test.go}
(cd ma944/src;go test -short -run '^TestMA944StoredRange$' -count=1 -v -timeout=240s)>ma944/raw/matrix.log 2>&1
