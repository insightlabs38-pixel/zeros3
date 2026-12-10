#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma939/qualify.exit ] && [ "$(cat ma939/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma939/qualify.exit.tmp; mv ma939/qualify.exit.tmp ma939/qualify.exit' EXIT
test "$(cat ma937/run.exit)" = 0
cat <<'HASHES' | sha256sum -c >ma939/raw/input-pins.txt
0747085f71a44c9e3e431429e30e4ea9cecb435dafa58db87509cd61447862b3  ma820/source/testing-harnesses/z3/gitz3/testdata/sha256-ofs.pack
1cfc73857445f997b448e64c31fb53967d7df51594a9d5c80de039ac3fe06d11  ma820/source/testing-harnesses/z3/gitz3/testdata/git-ref.pack
bcf8de31503f6699823cf8c78565302bb8a409309a9e3fb908a31a919bca882d  lr-git-semantic/data/nginx-lvl1.pack
7484f89707f5334f133577e7bdeb14098b4aae652dd7b13aa82962dd77b9ae9d  lr-git-semantic/data/jq-lvl9.pack
7268b12d25a41cbea2e7fd7daccd9f9d84638c4a8fa5e56faa126e0db055b035  ma820/source/testing-harnesses/testdata/i1c-git/lab-git.json
HASHES
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma939/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma939/source/
[ -e ma939/source/testdata ] || ln -s ../../ma796/qual/testdata ma939/source/testdata
[ -e ma939/source/testing-harnesses ] || ln -s ../../ma820/source/testing-harnesses ma939/source/testing-harnesses
python ma939/clean.py
gofmt -w ma939/source/{zeros3.go,ma939_test.go}
cp ma939/source/zeros3.go ma939/tmp/source-before.go
(cd ma939/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma939/raw/producer-regenerate.log 2>&1
for t in ma939/tmp/source-before.go ma939/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma939/tmp/no-stamp-"$f".go;done
cmp ma939/tmp/no-stamp-tmp.go ma939/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma879/pristine/zeros3.go ma939/source/zeros3.go >ma939/df64-git-inflater-reuse.patch || test "$?" = 1
cp ma879/pristine/zeros3.go ma939/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma939/reconstruct -p1 <ma939/df64-git-inflater-reuse.patch
cmp ma939/reconstruct/zeros3.go ma939/source/zeros3.go
(cd ma939/source;go test -race -short -v -run '^(TestMA939GitCheckedReuse|TestRepGitLabWireAndReaderAt|TestDF64SpanDescriptor|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma939/raw/qualify.log 2>&1
(cd ma939/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma939/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma939/zeros3.arm64 zeros3.go)>ma939/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma939/source/zeros3.go ma939/zeros3.{amd64,arm64} >ma939/raw/SHA256SUMS
