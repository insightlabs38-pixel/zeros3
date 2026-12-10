#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma845/run.exit ] && [ "$(cat ma845/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma845/run.exit.tmp;mv ma845/run.exit.tmp ma845/run.exit' EXIT
test "$(cat ma838/qualify.exit)" = 0
test "$(cat ma842/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma845/tmp"
cp ma838/source/zeros3.go ma845/src/zeros3.go
cp ma844/src/ma844_test.go ma845/src/ma844_test.go
for f in ma842/fixtures/*.pack;do cp -f -- "$f" ma845/src/testing-harnesses/z3/gitz3/testdata/;done
gofmt -w ma845/src/ma845_test.go
(cd ma845/src;go test -short -run '^TestMA845ExactGitRangeBaselinePricing$' -count=1 -v -timeout=165s)>ma845/raw/oracle.log 2>&1
