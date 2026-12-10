#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma821/run.exit.tmp; mv -f ma821/run.exit.tmp ma821/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOTOOLCHAIN=local TMPDIR="$PWD/ma821/tmp"
test "$(cat ma810/run.exit)" = 0
for i in 1 2 3;do
 (cd ma810/source; ../screen.test -test.v -test.run '^TestMA810SignedNativeRanges$/^text\.l19\.zst$' -test.timeout=75s)>ma821/raw/process-$i.log 2>&1
done
