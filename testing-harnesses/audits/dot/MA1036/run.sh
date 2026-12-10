#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1036/run.exit ] && [ "$(cat ma1036/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1036/run.exit.tmp; mv ma1036/run.exit.tmp ma1036/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1036/tmp"
cp ma879/pristine/*_test.go ma1036/src/
cp df6566/pristine/{go.mod,*_test.go} ma1036/src/
cp ma1036/receipt_test.go ma1036/src/ma1036_test.go
python3 ma1036/generate.py
gofmt -w ma1036/src/{zeros3.go,ma1036_test.go} ma1036/clean.go.txt
diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1036/clean.go.txt >ma1036/change.patch || [ "$?" = 1 ]
sha256sum ma808/inputs/{libarchive,git}.tar.gz >ma1036/raw/input-pins.txt
if ! grep -q "^PASS$" ma1036/raw/leaf.log 2>/dev/null; then (cd ma1036/src;go test -short -v -run '^TestMA1036HoldoutLeaf$' -bench '^BenchmarkMA1036$' -benchtime=65ms -count=3 -timeout=130s)>ma1036/raw/leaf.log 2>&1; fi
(cd ma1036/src;go test -short -v -run '^TestMA1036NativeRegion$' -count=1 -timeout=260s)>ma1036/raw/native.log 2>&1
