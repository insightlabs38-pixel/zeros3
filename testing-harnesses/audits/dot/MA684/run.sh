#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma684/tmp
avail=$(df -B1 --output=avail "$r" | tail -1);test "$avail" -ge $((2300*1024*1024)) || exit 4
export TMPDIR="$r/ma684/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma684/filesystem.txt
(cd ma684/source;go test -c -o ../screen.test)>ma684/compile.log 2>&1
rc=0
for mode in base skip-repeat skip-get alias;do
 for cohort in typebox vuecore;do
  (cd ma684/source;MA684_MODE="$mode" MA684_MANIFEST="$r/lr337/corpus/$cohort/manifest.tsv" ../screen.test -test.v -test.run '^TestMA684AuthenticWarmPlans$' -test.count=2)>"ma684/$cohort.$mode.log" 2>&1||rc=1
 done
done
exit "$rc"
