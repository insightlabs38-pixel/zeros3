#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma990/run.exit ] && [ "$(cat ma990/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma990/run.exit.tmp; mv ma990/run.exit.tmp ma990/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma990/tmp"
if [ ! -f ma990/raw/fixture-pins.txt ];then
 cp "$d/toolchain/go/bin/go" ma990/data/go-linux
 CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags=-buildid= -o ma990/data/gofmt-windows.exe cmd/gofmt >ma990/raw/windows-fixture-build.log 2>&1
 sha256sum ma990/data/{go-linux,gofmt-windows.exe} >ma990/raw/fixture-pins.txt.pending
 mv ma990/raw/fixture-pins.txt.pending ma990/raw/fixture-pins.txt
fi
sha256sum -c ma990/raw/fixture-pins.txt >ma990/raw/input-pins.txt
cp ma879/pristine/*_test.go ma990/src/
cp df6566/pristine/{go.mod,*_test.go} ma990/src/
python3 ma990/generate.py
gofmt -w ma990/src/{zeros3.go,ma990_test.go}
(cd ma990/src;go test -short -run '^TestMA990NativeExecutableBuild$' -count=1 -v -timeout=270s)>ma990/raw/matrix.log 2>&1
