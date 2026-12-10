#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma822/run.exit.tmp; mv -f ma822/run.exit.tmp ma822/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOTOOLCHAIN=local TMPDIR="$PWD/ma822/tmp"
test "$(cat ma815/run.exit)" = 0
for i in 1 2 3;do
 (cd ma815/source; ../screen.test -test.v -test.run '^TestMA815NativeSetup$/^(reach|text)\.l19\.zst$' -test.timeout=100s)>ma822/raw/process-$i.log 2>&1
done
