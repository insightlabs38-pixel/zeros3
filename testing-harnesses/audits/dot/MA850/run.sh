#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma850/run.exit ] && [ "$(cat ma850/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma850/run.exit.tmp;mv ma850/run.exit.tmp ma850/run.exit' EXIT
test "$(cat ma838/qualify.exit)" = 0
test "$(cat ma842/run.exit)" = 0
test "$(cat ma846/run.exit)" = 0
test "$(cat ma848/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma850/tmp"
cp ma838/source/zeros3.go ma850/src/zeros3.go
cp ma844/src/ma844_test.go ma850/src/ma844_test.go
cp ma846/src/ma846_test.go ma850/src/ma846_test.go
for f in ma842/fixtures/*.pack;do cp -f -- "$f" ma850/src/testing-harnesses/z3/gitz3/testdata/;done
gofmt -w ma850/src/ma850_test.go
(cd ma850/src;go test -short -run '^(TestMA850GitSizedStreamTimed|TestMA850ExactErrorDoesNotEmit)$' -count=1 -v -timeout=230s)>ma850/raw/oracle.log 2>&1
