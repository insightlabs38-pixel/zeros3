#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock; flock -w 1200 9
if [ -f ma882/run.exit ] && [ "$(cat ma882/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma882/run.exit.tmp; mv ma882/run.exit.tmp ma882/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma882/tmp"
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
cp ma879/pristine/{go.mod,zeros3.go} ma879/pristine/*_test.go ma882/src/
cp ma869/inputs.tsv ma882/
cp ma869/data/*_16384.sst ma882/data/
sha256sum ma882/data/*.sst >ma882/raw/fixtures.txt
python ma882/make-test.py
gofmt -w ma882/src/ma882_test.go
(cd ma882/src;go test -short -run '^TestMA882BoundedRepackPayback$' -count=1 -v -timeout=240s)>ma882/raw/panel.log 2>&1
