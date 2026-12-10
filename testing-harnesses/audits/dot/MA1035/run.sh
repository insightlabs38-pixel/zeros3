#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1035/run.exit ] && [ "$(cat ma1035/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1035/run.exit.tmp; mv ma1035/run.exit.tmp ma1035/run.exit' EXIT
test "$(cat ma1031/run.exit)" = 0
test "$(cat ma1033/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1035/tmp"
cp ma879/pristine/*_test.go ma1035/src/
cp df6566/pristine/{go.mod,*_test.go} ma1035/src/
cp ma1033/src/ma1033_old_test.go ma1035/src/
cp ma1031/src/{ma1031_ref_test.go,ma1031_test.go} ma1035/src/
sed -i 's/dwDcoreLiteralBytes(o)/ma1035LiteralBytes(o)/g' ma1035/src/ma1031_test.go
printf '\nfunc ma1035LiteralBytes(o []dwDcoreOp) int64 {return dwDcoreStats(o).LitBytes}\n' >>ma1035/src/ma1031_test.go
python3 ma1035/generate.py
gofmt -w ma1035/src/{zeros3.go,ma1035_test.go,ma1031_test.go}
diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1035/src/zeros3.go >ma1035/change.patch || [ "$?" = 1 ]
(cd ma1035/src;go test -short -v -run '^Test(MA1035(RefineExact|GraphExact)|MA1031EstimatorExact|AuthorityWindowedDelta|DF42WindowedShared|C14SparseXDInNativeGraph)$' -count=1 -timeout=150s)>ma1035/raw/focused.log 2>&1
(cd ma1035/src;go test -race -short -v -run '^Test(MA1035(RefineExact|GraphExact)|MA1031EstimatorExact|AuthorityWindowedDelta)$' -count=1 -timeout=160s)>ma1035/raw/race.log 2>&1
(cd ma1035/src;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../tmp/zeros3-linux-amd64 zeros3.go)
(cd ma1035/src;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../tmp/zeros3-linux-arm64 zeros3.go)
sha256sum ma1035/tmp/zeros3-linux-* >ma1035/raw/binary-pins.txt
