#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p lr337/tmp
avail=$(df -B1 --output=avail "$r" | tail -1);test "$avail" -ge $((2300*1024*1024)) || exit 4
export TMPDIR="$r/lr337/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
test "$(cat lr337/acquire.exit)" = 0
df -T "$TMPDIR" >lr337/filesystem.txt
(cd lr337/source;go test -c -o ../screen.test)>lr337/compile.log 2>&1
status=0
for round in 1 2;do
 if test "$round" = 1;then cell="typebox vuecore spdx";modes="stock layout replan";else cell="spdx typebox vuecore";modes="replan layout stock";fi
 for cohort in $cell;do
  for mode in $modes;do
   (cd lr337/source;LR337_MODE="$mode" LR337_MANIFEST="$r/lr337/corpus/$cohort/manifest.tsv" ../screen.test -test.v -test.run '^TestLR337GroupsSignedAfterPrune$' -test.count=1)>"lr337/$cohort.$mode.$round.log" 2>&1 || status=1
  done
 done
done
exit "$status"
