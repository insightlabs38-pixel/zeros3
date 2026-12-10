#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1067/run.exit ] && [ "$(cat ma1067/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1067/run.exit.tmp; mv ma1067/run.exit.tmp ma1067/run.exit' EXIT
test "$(cat ma1064/run.exit)" = 0
(cd lr403;sha256sum -c raw/input-pins.txt)
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1067/tmp"
cp ma879/pristine/*_test.go ma1067/src/
cp df6566/pristine/{go.mod,*_test.go} ma1067/src/
python3 ma1067/generate.py
gofmt -w ma1067/src/{zeros3.go,ma1067_test.go}
diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1067/src/zeros3.go >ma1067/change.patch || [ "$?" = 1 ]
(cd ma1067/src;go test -short -v -run '^Test(MA1067(CaptureBounds|Match|Native)|AuthorityZN7ModelHistory|AuthorityZN7BaseRetentionRevertAndFeature)$' -count=1 -timeout=200s)>ma1067/raw/focused.log 2>&1
(cd ma1067/src;go test -race -short -v -run '^Test(MA1067(CaptureBounds|Match|Native)|AuthorityZN7ModelHistory)$' -count=1 -timeout=170s)>ma1067/raw/race.log 2>&1
(cd ma1067/src;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../tmp/zeros3-linux-amd64 zeros3.go)
(cd ma1067/src;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../tmp/zeros3-linux-arm64 zeros3.go)
sha256sum ma1067/tmp/zeros3-linux-* >ma1067/raw/binary-pins.txt
