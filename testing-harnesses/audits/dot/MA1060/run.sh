#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1060/run.exit ] && [ "$(cat ma1060/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1060/run.exit.tmp; mv ma1060/run.exit.tmp ma1060/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1060/tmp"
cp ma879/pristine/*_test.go ma1060/src/
cp df6566/pristine/{go.mod,*_test.go} ma1060/src/
python3 ma1060/generate.py
gofmt -w ma1060/src/{zeros3.go,ma1060_test.go,ma1060_ref_test.go}
diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1060/src/zeros3.go >ma1060/change.patch || [ "$?" = 1 ]
(cd ma1060/src;go test -short -v -run '^Test(MA1060(Proxy|Narrow)Exact|AuthorityZN7ModelHistory|AuthorityZN7LlamaCrossFormatAliases|ZN7EncoderStoresNonportableWindowsAsBytes)$' -count=1 -timeout=160s)>ma1060/raw/focused.log 2>&1
(cd ma1060/src;go test -race -short -v -run '^Test(MA1060(Proxy|Narrow)Exact|AuthorityZN7ModelHistory)$' -count=1 -timeout=155s)>ma1060/raw/race.log 2>&1
(cd ma1060/src;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../tmp/zeros3-linux-amd64 zeros3.go)
(cd ma1060/src;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../tmp/zeros3-linux-arm64 zeros3.go)
sha256sum ma1060/tmp/zeros3-linux-* >ma1060/raw/binary-pins.txt
