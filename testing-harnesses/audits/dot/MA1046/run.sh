#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1046/run.exit ] && [ "$(cat ma1046/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1046/run.exit.tmp; mv ma1046/run.exit.tmp ma1046/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1046/tmp"
cp ma879/pristine/*_test.go ma1046/src/
cp df6566/pristine/{go.mod,*_test.go} ma1046/src/
python3 ma1046/generate.py
gofmt -w ma1046/src/{zeros3.go,ma1046_test.go,ma1046_ref_test.go}
diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1046/src/zeros3.go >ma1046/change.patch || [ "$?" = 1 ]
(cd ma1046/src;go test -short -v -run '^Test(MA1046Exact|AuthorityWindowedDelta|DF30WindowedLifecycle|DF42WindowedShared|FB12WindowedDryAllocationMatchesPublication)$' -count=1 -timeout=170s)>ma1046/raw/focused.log 2>&1
(cd ma1046/src;go test -race -short -v -run '^Test(MA1046Exact|AuthorityWindowedDelta|FB12WindowedDryAllocationMatchesPublication)$' -count=1 -timeout=160s)>ma1046/raw/race.log 2>&1
(cd ma1046/src;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../tmp/zeros3-linux-amd64 zeros3.go)
(cd ma1046/src;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../tmp/zeros3-linux-arm64 zeros3.go)
sha256sum ma1046/tmp/zeros3-linux-* >ma1046/raw/binary-pins.txt
