#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1053/run.exit ] && [ "$(cat ma1053/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1053/run.exit.tmp; mv ma1053/run.exit.tmp ma1053/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1053/tmp"
cp ma879/pristine/*_test.go ma1053/src/
cp df6566/pristine/{go.mod,*_test.go} ma1053/src/
cp ma1053/receipt_test.go ma1053/src/ma1053_test.go
python3 ma1053/generate.py
gofmt -w ma1053/src/{zeros3.go,ma1053_test.go}
sha256sum ma808/inputs/{libarchive,git}.tar.gz >ma1053/raw/input-pins.txt
(cd ma1053/src;go test -short -v -run '^TestMA1053PackedPages$' -count=1 -timeout=270s)>ma1053/raw/matrix.log 2>&1
