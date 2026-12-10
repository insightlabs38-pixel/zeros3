#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma928/run.exit ] && [ "$(cat ma928/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma928/run.exit.tmp; mv ma928/run.exit.tmp ma928/run.exit' EXIT
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
cat <<'HASHES' | sha256sum -c >ma928/raw/pinned-fixtures.txt
f6b82b73e9eb691ab1b47f958e4f9d3595ca97c96a86ca7aed2a0b4555df3e6c  ma820/source/testing-harnesses/z3/gitz3/testdata/git-ofs.pack
1cfc73857445f997b448e64c31fb53967d7df51594a9d5c80de039ac3fe06d11  ma820/source/testing-harnesses/z3/gitz3/testdata/git-ref.pack
54e064a51246923db846e850af800cac4a51c1278d9fcc425aae3c7023163925  ma820/source/testing-harnesses/z3/gitz3/testdata/libarchive-ofs.pack
d3209c993f3a9d4949593bf4dcfed68e18533153fc4cfff353e59e528089f6d5  ma820/source/testing-harnesses/z3/gitz3/testdata/libarchive-ref.pack
56efa60f3b46f3aac3698ae359bf57fd4cd57df5972650c1d304584f34f36310  ma849/archives/curl-8_17_0.tar.gz
HASHES
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma928/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma928/src/
python ma928/generate.py
gofmt -w ma928/src/{zeros3.go,ma928_test.go}
(cd ma928/src;go test -short -run '^TestMA928NativeGitTable$' -count=1 -v -timeout=240s)>ma928/raw/matrix.log 2>&1
