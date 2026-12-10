#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1031/run.exit ] && [ "$(cat ma1031/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1031/run.exit.tmp; mv ma1031/run.exit.tmp ma1031/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1031/tmp"
cp ma879/pristine/*_test.go ma1031/src/
cp df6566/pristine/{go.mod,*_test.go} ma1031/src/
cp ma1031/receipt_test.go ma1031/src/ma1031_test.go
python3 ma1031/generate.py
gofmt -w ma1031/src/{zeros3.go,ma1031_test.go}
diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1031/src/zeros3.go >ma1031/change.patch || [ "$?" = 1 ]
(cd ma1031/src;go test -short -v -run '^Test(MA1031EstimatorExact|AuthorityWindowedDelta|DF30SignedWindowed|B7Graph|DF42WindowedShared|C14SparseXDInNativeGraph)$' -bench '^BenchmarkMA1031$' -benchtime=130ms -count=3 -timeout=260s)>ma1031/raw/matrix.log 2>&1
