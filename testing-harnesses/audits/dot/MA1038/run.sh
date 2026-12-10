#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1038/run.exit ] && [ "$(cat ma1038/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1038/run.exit.tmp; mv ma1038/run.exit.tmp ma1038/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1038/tmp"
cp ma879/pristine/*_test.go ma1038/src/
cp df6566/pristine/{go.mod,*_test.go} ma1038/src/
python3 ma1038/generate.py
gofmt -w ma1038/src/{zeros3.go,ma1038_test.go,ma1038_stock_test.go}
diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1038/src/zeros3.go >ma1038/change.patch || [ "$?" = 1 ]
sha256sum ma808/inputs/{libarchive,git}.tar.gz >ma1038/raw/input-pins.txt
(cd ma1038/src;go test -short -v -run '^Test(MA1038(Exact|Memory)|AuthorityWindowedDelta|DF30WindowedLifecycle|DF42WindowedShared|FB12WindowedDryAllocationMatchesPublication)$' -bench '^BenchmarkMA1038File$' -benchtime=140ms -count=1 -timeout=220s)>ma1038/raw/focused.log 2>&1
(cd ma1038/src;go test -race -short -v -run '^Test(MA1038Exact|AuthorityWindowedDelta|DF30WindowedLifecycle)$' -count=1 -timeout=180s)>ma1038/raw/race.log 2>&1
(cd ma1038/src;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../tmp/zeros3-linux-amd64 zeros3.go)
(cd ma1038/src;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../tmp/zeros3-linux-arm64 zeros3.go)
sha256sum ma1038/tmp/zeros3-linux-* >ma1038/raw/binary-pins.txt
