#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma994/legacy.exit ] && [ "$(cat ma994/legacy.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma994/legacy.exit.tmp; mv ma994/legacy.exit.tmp ma994/legacy.exit' EXIT
test "$(cat ma994/qualify.exit)" = 0
test -s ma994/df6566-executable-single-unit-map.patch
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache"
# The fixture explicitly sets GOFLAGS=, so use a probe-only Go shim.
export MA994_GO="$d/toolchain/go/bin/go" PATH="$PWD/ma994/tools:$PATH"
chmod u+x ma994/tools/go
export TMPDIR=/tmp
binary="$PWD/ma994/tmp/legacy.test"
(cd ma994/source; "$MA994_GO" test -race -c -o "$binary"; "$binary" -test.short -test.v -test.run '^(TestB9ExeNormalizeExact|TestB9ExeRepresentation)$' -test.count=1 -test.timeout=180s)>ma994/raw/legacy.log 2>&1
! grep -q '^--- SKIP:' ma994/raw/legacy.log
