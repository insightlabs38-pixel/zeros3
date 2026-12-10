#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma987/run.exit ] && [ "$(cat ma987/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma987/run.exit.tmp; mv ma987/run.exit.tmp ma987/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
sha256sum -c ma982/raw/input-pins.txt >ma987/raw/input-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma987/tmp"
if ! [ -s ma987/raw/binary.sha ] || ! sha256sum -c ma987/raw/binary.sha >/dev/null 2>&1;then
 cp ma879/pristine/*_test.go ma987/src/
 cp df6566/pristine/{go.mod,*_test.go} ma987/src/
 python3 ma987/generate.py
 gofmt -w ma987/src/{zeros3.go,ma987_test.go}
 (cd ma987/src;go test -c -o ../bench.test)>ma987/raw/build.log 2>&1
 sha256sum ma987/bench.test >ma987/raw/binary.sha
fi
(cd ma987/src; ../bench.test -test.short -test.v -test.run '^TestMA987NestedSQLiteFileSource$' -test.timeout=180s)>ma987/raw/matrix.log 2>&1
