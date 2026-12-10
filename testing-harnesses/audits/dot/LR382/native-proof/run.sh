#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma844/run.exit ] && [ "$(cat ma844/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma844/run.exit.tmp;mv ma844/run.exit.tmp ma844/run.exit' EXIT
test "$(cat ma838/qualify.exit)" = 0
test "$(cat ma842/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma844/tmp"
cp ma838/source/zeros3.go ma844/src/zeros3.go
for f in ma842/fixtures/*.pack;do cp -f -- "$f" ma844/src/testing-harnesses/z3/gitz3/testdata/;done
gofmt -w ma844/src/ma844_test.go
(cd ma844/src;go test -short -run '^TestMA844NativeProofOnlyGitSpanOracle$' -count=1 -v -timeout=165s)>ma844/raw/oracle.log 2>&1
