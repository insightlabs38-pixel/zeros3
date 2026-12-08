#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma686/tmp
avail=$(df -B1 --output=avail "$r" | tail -1);test "$avail" -ge $((2300*1024*1024)) || exit 4
export TMPDIR="$r/ma686/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma686/filesystem.txt
(cd ma686/source;go test -c -o ../screen.test)>ma686/compile.log 2>&1
for m in base hold-graph no-force alias;do
 for family in typebox vuecore;do
  (cd ma686/source;MA686_MODE="$m" MA686_MANIFEST="$r/lr337/corpus/$family/manifest.tsv" ../screen.test -test.v -test.run '^TestMA686ReportHeapBoundary$' -test.count=2)>"ma686/$family.$m.log" 2>&1
 done
done
