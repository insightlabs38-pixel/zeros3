#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma848/run.exit ] && [ "$(cat ma848/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma848/run.exit.tmp;mv ma848/run.exit.tmp ma848/run.exit' EXIT
test "$(cat ma838/qualify.exit)" = 0
test "$(cat ma842/run.exit)" = 0
test "$(cat ma846/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma848/tmp"
cp ma838/source/zeros3.go ma848/src/zeros3.go
cp ma844/src/ma844_test.go ma848/src/ma844_test.go
cp ma846/src/ma846_test.go ma848/src/ma846_test.go
for f in ma842/fixtures/*.pack;do cp -f -- "$f" ma848/src/testing-harnesses/z3/gitz3/testdata/;done
gofmt -w ma848/src/ma848_test.go
(cd ma848/src;go test -short -run '^TestMA848GitWorkingSetTimed$' -count=1 -v -timeout=230s)>ma848/raw/oracle.log 2>&1
