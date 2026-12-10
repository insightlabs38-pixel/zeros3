#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock; flock -w 1200 9
if [ -f ma878/run.exit ] && [ "$(cat ma878/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma878/run.exit.tmp; mv ma878/run.exit.tmp ma878/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma878/tmp"
cp df63/{go.mod,zeros3.go} df63/*_test.go ma878/src/
cp ma869/inputs.tsv ma878/
cp ma869/data/*_4096.sst ma878/data/
sha256sum ma878/data/*.sst >ma878/raw/fixtures.txt
python ma878/make-test.py
gofmt -w ma878/src/ma878_test.go
(cd ma878/src;go test -short -run '^TestMA878CurrentAndRecompressedStorage$' -count=1 -v -timeout=240s)>ma878/raw/panel.log 2>&1
