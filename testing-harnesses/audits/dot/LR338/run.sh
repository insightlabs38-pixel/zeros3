#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p lr338/tmp
avail=$(df -B1 --output=avail "$r" | tail -1);test "$avail" -ge $((2300*1024*1024)) || exit 4
export TMPDIR="$r/lr338/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >lr338/filesystem.txt
(cd lr338/source;go test -c -o ../screen.test)>lr338/compile.log 2>&1
status=0
for round in 1 2;do
 if test "$round" = 1;then cell="typebox vuecore";modes="replan read survivor both";else cell="vuecore typebox";modes="both survivor read replan";fi
 for cohort in $cell;do
  for mode in $modes;do
   (cd lr338/source;LR338_MODE="$mode" LR338_MANIFEST="$r/lr337/corpus/$cohort/manifest.tsv" ../screen.test -test.v -test.run '^TestLR338GroupsSignedAfterPrune$' -test.count=1)>"lr338/$cohort.$mode.$round.log" 2>&1 || status=1
  done
 done
done
exit "$status"
