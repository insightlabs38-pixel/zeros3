#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma856/run.exit ] && [ "$(cat ma856/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma856/run.exit.tmp;mv ma856/run.exit.tmp ma856/run.exit' EXIT
test "$(cat ma838/qualify.exit)" = 0
test "$(cat ma849/run.exit)" = 0
test "$(cat ma853/run.exit)" = 0
test "$(cat ma855/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma856/tmp"
cp ma838/source/zeros3.go ma856/src/zeros3.go
cp ma855/src/ma855_test.go ma856/src/ma855_test.go
for f in ma842/fixtures/*.pack ma849/fixtures/*.pack;do cp -f -- "$f" ma856/src/testing-harnesses/z3/gitz3/testdata/;done
gofmt -w ma856/src/ma856_test.go
(cd ma856/src;go test -short -run '^TestMA856FreshGitRefOnlyAdmission$' -count=1 -v -timeout=235s)>ma856/raw/storage.log 2>&1
