#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma855/run.exit ] && [ "$(cat ma855/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma855/run.exit.tmp;mv ma855/run.exit.tmp ma855/run.exit' EXIT
test "$(cat ma838/qualify.exit)" = 0
test "$(cat ma849/run.exit)" = 0
test "$(cat ma853/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma855/tmp"
cp ma838/source/zeros3.go ma855/src/zeros3.go
for f in ma842/fixtures/*.pack ma849/fixtures/*.pack;do cp -f -- "$f" ma855/src/testing-harnesses/z3/gitz3/testdata/;done
gofmt -w ma855/src/ma855_test.go
(cd ma855/src;go test -short -run '^TestMA855GitRetentionPrunedStorage$' -count=1 -v -timeout=235s)>ma855/raw/storage.log 2>&1
