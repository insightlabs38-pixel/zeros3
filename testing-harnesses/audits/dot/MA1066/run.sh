#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1066/run.exit ] && [ "$(cat ma1066/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1066/run.exit.tmp; mv ma1066/run.exit.tmp ma1066/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
(cd lr403;sha256sum -c raw/input-pins.txt)
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1066/tmp"
cp ma879/pristine/*_test.go ma1066/src/
cp df6566/pristine/{go.mod,*_test.go} ma1066/src/
python3 ma1066/generate.py
gofmt -w ma1066/src/{zeros3.go,ma1066_test.go,ma1066_real_test.go}
diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1066/src/zeros3.go >ma1066/change.patch || [ "$?" = 1 ]
(cd ma1066/src;go test -short -v -run '^Test(MA1066(NarrowWindow|RealZN7)|AuthorityZN7ModelHistory|AuthorityZN7LlamaCrossFormatAliases|ZN7EncoderStoresNonportableWindowsAsBytes)$' -count=1 -timeout=180s)>ma1066/raw/focused.log 2>&1
(cd ma1066/src;go test -race -short -v -run '^Test(MA1066NarrowWindow|AuthorityZN7ModelHistory|AuthorityZN7LlamaCrossFormatAliases)$' -count=1 -timeout=150s)>ma1066/raw/race.log 2>&1
(cd ma1066/src;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../tmp/zeros3-linux-amd64 zeros3.go)
(cd ma1066/src;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../tmp/zeros3-linux-arm64 zeros3.go)
sha256sum ma1066/tmp/zeros3-linux-* >ma1066/raw/binary-pins.txt
