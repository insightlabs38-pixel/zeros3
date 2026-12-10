#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 600 9
if [ -f ma831/run.exit ] && [ "$(cat ma831/run.exit)" = 0 ];then exit 0;fi
trap 'rc=$?; printf "%s\n" "$rc" >ma831/run.exit.tmp;mv -f ma831/run.exit.tmp ma831/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma831/tmp"
test "$(cat ma828/qualify.exit)" = 0
(cd ma831/source;go test -c -o ../screen.test)>ma831/raw/compile.log 2>&1
(cd ma831/source;../screen.test -test.v -test.run '^TestMA831NativeSkipRangeGeometry$' -test.timeout=180s)>ma831/raw/matrix.log 2>&1
