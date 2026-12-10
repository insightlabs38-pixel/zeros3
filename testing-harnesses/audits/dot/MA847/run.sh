#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma847/run.exit ] && [ "$(cat ma847/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma847/run.exit.tmp;mv ma847/run.exit.tmp ma847/run.exit' EXIT
test "$(cat ma838/qualify.exit)" = 0
test "$(cat ma842/run.exit)" = 0
test "$(cat ma846/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma847/tmp"
cp ma838/source/zeros3.go ma847/src/zeros3.go
cp ma844/src/ma844_test.go ma847/src/ma844_test.go
cp ma846/src/ma846_test.go ma847/src/ma846_test.go
for f in ma842/fixtures/*.pack;do cp -f -- "$f" ma847/src/testing-harnesses/z3/gitz3/testdata/;done
gofmt -w ma847/src/ma847_test.go
(cd ma847/src;go test -short -run '^TestMA847GitWorkingSetCachePricing$' -count=1 -v -timeout=165s)>ma847/raw/oracle.log 2>&1
