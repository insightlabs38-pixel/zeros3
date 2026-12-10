#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma811/repeat.exit.tmp; mv -f ma811/repeat.exit.tmp ma811/repeat.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOTOOLCHAIN=local TMPDIR="$PWD/ma811/tmp"
test "$(cat ma808/run.exit)" = 0
for i in 1 2; do
 (cd ma808/source; ../screen.test -test.v -test.run '^TestMA808NativeSetup$/^zeros3-source\.l3\.zst$' -test.timeout=145s)>ma811/raw/repeat-$i.log 2>&1
done
