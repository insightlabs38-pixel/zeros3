#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma692/tmp
avail=$(df -B1 --output=avail "$r" | tail -1);test "$avail" -ge $((2300*1024*1024)) || exit 4
export TMPDIR="$r/ma692/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma692/filesystem.txt
(cd ma692/source;go test -c -o ../screen.test)>ma692/compile.log 2>&1
rc=0
for mode in base migrated presence presence-live;do
 for family in typebox vuecore;do
  (cd ma692/source;MA692_MODE="$mode" MA692_MANIFEST="$r/lr337/corpus/$family/manifest.tsv" ../screen.test -test.v -test.run '^TestMA692AuthenticWarmPlans$' -test.count=2)>"ma692/$family.$mode.log" 2>&1||rc=1
 done
done
exit "$rc"
