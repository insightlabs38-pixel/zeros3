#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1052/run.exit ] && [ "$(cat ma1052/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1052/run.exit.tmp; mv ma1052/run.exit.tmp ma1052/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
for p in ma1035 ma1038 ma1046 ma1050; do test "$(cat "$p/run.exit")" = 0; done
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1052/tmp"
cp ma879/pristine/*_test.go ma1052/src/
cp df6566/pristine/{go.mod,zeros3.go,*_test.go} ma1052/src/
cp ma1035/src/{ma1033_old_test.go,ma1035_test.go,ma1031_ref_test.go,ma1031_test.go} ma1052/src/
cp ma1046/src/{ma1046_ref_test.go,ma1046_test.go} ma1052/src/
cp ma1050/src/{ma1050_ref_test.go,ma1050_test.go} ma1052/src/
: >ma1052/raw/apply.log
for p in ma1035/change.patch ma1050/combined.patch ma1046/change.patch;do
  echo "$p" >>ma1052/raw/apply.log
  patch --batch --fuzz=0 -p1 -d ma1052/src < "$p" >>ma1052/raw/apply.log
done
sha256sum ma1052/src/zeros3.go >ma1052/raw/source-pin.txt
diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1052/src/zeros3.go >ma1052/combined.patch || [ "$?" = 1 ]
(cd ma1052/src;go test -short -v -run '^Test(MA1035(RefineExact|GraphExact)|MA1031EstimatorExact|MA1046Exact|MA1050(Exact|SparseRecord)|AuthorityWindowedDelta|DF30WindowedLifecycle|DF42WindowedShared|C14SparseXDInNativeGraph|FB12WindowedDryAllocationMatchesPublication)$' -count=1 -timeout=200s)>ma1052/raw/focused.log 2>&1
(cd ma1052/src;go test -race -short -v -run '^Test(MA1035(RefineExact|GraphExact)|MA1046Exact|MA1050SparseRecord|AuthorityWindowedDelta|FB12WindowedDryAllocationMatchesPublication)$' -count=1 -timeout=180s)>ma1052/raw/race.log 2>&1
(cd ma1052/src;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../tmp/zeros3-linux-amd64 zeros3.go)
(cd ma1052/src;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../tmp/zeros3-linux-arm64 zeros3.go)
sha256sum ma1052/tmp/zeros3-linux-* >ma1052/raw/binary-pins.txt
