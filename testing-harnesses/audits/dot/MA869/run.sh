#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock; flock -w 1200 9
if [ -f ma869/run.exit ] && [ "$(cat ma869/run.exit)" = 0 ]; then exit 0; fi
trap 'r=$?; echo "$r" >ma869/run.exit.tmp; mv ma869/run.exit.tmp ma869/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma869/tmp"
if [ "$(find ma869/data -maxdepth 1 -name '*.sst' -type f | wc -l)" != 18 ];then
 bash ma869/acquire-rocks.sh >ma869/raw/acquire.log 2>&1
 PYTHONPATH="$PWD/ma869/tmp/rocks-fixture-tool" python ma869/fixturegen.py >ma869/raw/fixtures.txt 2>&1
 rm -r -- ma869/tmp/rocks-fixture-tool
 rm -- ma869/tmp/rocksdict-0.3.28-cp312-cp312-manylinux_2_28_x86_64.whl ma869/tmp/rocksdict.json
fi
cp df63/{go.mod,zeros3.go} df63/*_test.go ma869/src/
# This panel uses only its verified neighboring fixture directory; no checkout fixture symlink needed.
gofmt -w ma869/src/ma869_test.go
(cd ma869/src; go test -short -run '^TestMA869VersionedSSTStorage$' -count=1 -v -timeout=360s)>ma869/raw/panel.log 2>&1
