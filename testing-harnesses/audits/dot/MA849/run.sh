#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma849/run.exit ] && [ "$(cat ma849/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma849/run.exit.tmp;mv ma849/run.exit.tmp ma849/run.exit' EXIT
test "$(cat ma838/qualify.exit)" = 0
test "$(cat ma842/run.exit)" = 0
test "$(cat ma846/run.exit)" = 0
test "$(cat ma850/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma849/tmp"
cp ma838/source/zeros3.go ma849/src/zeros3.go
cp ma844/src/ma844_test.go ma849/src/ma844_test.go
cp ma846/src/ma846_test.go ma849/src/ma846_test.go
bash ma849/acquire.sh >ma849/raw/acquire.log 2>ma849/raw/acquire.stderr
{ git --version; python ma849/fixtures.py; } >ma849/raw/fixtures.log 2>&1
for f in ma849/fixtures/*.pack;do cp -f -- "$f" ma849/src/testing-harnesses/z3/gitz3/testdata/;done
gofmt -w ma849/src/ma849_test.go
(cd ma849/src;go test -short -run '^(TestMA849NaturalReleaseGitHoldout|TestMA849ExactErrorDoesNotEmit)$' -count=1 -v -timeout=300s)>ma849/raw/oracle.log 2>&1
