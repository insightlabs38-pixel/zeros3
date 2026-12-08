#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma682/tmp
avail=$(df -B1 --output=avail "$r" | tail -1);test "$avail" -ge $((2300*1024*1024)) || exit 4
export TMPDIR="$r/ma682/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma682/filesystem.txt
(cd ma682/source;go test -c -o ../screen.test)>ma682/compile.log 2>&1
rc=0
for mode in base packed alias;do
 for cohort in typebox vuecore;do
  (cd ma682/source;MA682_MODE="$mode" MA682_MANIFEST="$r/lr337/corpus/$cohort/manifest.tsv" ../screen.test -test.v -test.run '^TestMA682AuthenticWarmPlans$' -test.count=2)>"ma682/$cohort.$mode.log" 2>&1||rc=1
 done
done
exit "$rc"
