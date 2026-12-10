#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma846/run.exit ] && [ "$(cat ma846/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma846/run.exit.tmp;mv ma846/run.exit.tmp ma846/run.exit' EXIT
test "$(cat ma838/qualify.exit)" = 0
test "$(cat ma842/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma846/tmp"
cp ma838/source/zeros3.go ma846/src/zeros3.go
cp ma844/src/ma844_test.go ma846/src/ma844_test.go
for f in ma842/fixtures/*.pack;do cp -f -- "$f" ma846/src/testing-harnesses/z3/gitz3/testdata/;done
gofmt -w ma846/src/ma846_test.go
(cd ma846/src;go test -short -run '^TestMA846CompactVerifiedGitSpanPlan$' -count=1 -v -timeout=165s)>ma846/raw/oracle.log 2>&1
