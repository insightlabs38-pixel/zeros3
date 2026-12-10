#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma864/run.exit ] && [ "$(cat ma864/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma864/run.exit.tmp;mv ma864/run.exit.tmp ma864/run.exit' EXIT
test "$(grep -c 'MA862 name=' ma862/raw/matrix.log)" = 112
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma864/tmp"
cp ma862/data/{pebble-v7,rocksdb_lz4hc_small}.sst ma864/data/
if [ ! -s ma864/data/wide_plain.sst ]||[ ! -s ma864/data/wide_snappy.sst ];then
 if [ ! -d ma864/tmp/rocks-fixture-tool/rocksdict ];then bash ma864/acquire-rocks.sh;fi
 PYTHONPATH="$PWD/ma864/tmp/rocks-fixture-tool" python ma864/fixturegen.py >ma864/raw/generate.log 2>&1
 rm -r -- ma864/tmp/rocks-fixture-tool
 rm -- ma864/tmp/rocksdict-0.3.28-cp312-cp312-manylinux_2_28_x86_64.whl ma864/tmp/rocksdict.json
fi
sha256sum ma864/data/*.sst >ma864/raw/fixtures.txt
python ma864/generate.py
gofmt -w ma864/src/{zeros3.go,ma864_test.go}
(cd ma864/src;go test -short -run '^TestMA864NativeWideSSTPreparedRangeCost$' -count=1 -v -timeout=190s)>ma864/raw/matrix.log 2>&1
