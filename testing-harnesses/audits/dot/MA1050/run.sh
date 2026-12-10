#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1050/run.exit ] && [ "$(cat ma1050/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1050/run.exit.tmp; mv ma1050/run.exit.tmp ma1050/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1050/tmp"
cp ma879/pristine/*_test.go ma1050/src/
cp df6566/pristine/{go.mod,*_test.go} ma1050/src/
python3 ma1050/generate.py
gofmt -w ma1050/src/{zeros3.go,ma1050_test.go,ma1050_ref_test.go} ma1050/baseline.go.txt
diff -u --label a/zeros3.go --label b/zeros3.go ma1050/baseline.go.txt ma1050/src/zeros3.go >ma1050/add-on.patch || [ "$?" = 1 ]
diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1050/src/zeros3.go >ma1050/combined.patch || [ "$?" = 1 ]
(cd ma1050/src;go test -short -v -run '^Test(MA1050(Exact|SparseRecord)|AuthorityWindowedDelta|DF42WindowedShared)$' -count=1 -timeout=200s)>ma1050/raw/focused.log 2>&1
(cd ma1050/src;go test -race -short -v -run '^Test(MA1050(Exact|SparseRecord)|AuthorityWindowedDelta)$' -count=1 -timeout=190s)>ma1050/raw/race.log 2>&1
(cd ma1050/src;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../tmp/zeros3-linux-amd64 zeros3.go)
(cd ma1050/src;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../tmp/zeros3-linux-arm64 zeros3.go)
sha256sum ma1050/tmp/zeros3-linux-* >ma1050/raw/binary-pins.txt
