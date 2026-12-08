#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma680/tmp ma680/entries
avail=$(df -B1 --output=avail "$r" | tail -1);test "$avail" -ge $((2300*1024*1024)) || exit 4
export TMPDIR="$r/ma680/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma680/filesystem.txt
(cd ma680/source;go test -c -o ../screen.test)>ma680/compile.log 2>&1
status=0
for family in typebox vuecore babel svelte;do
 case "$family" in typebox|vuecore) corpus="$r/lr337/corpus";; *) corpus="$r/lr339/corpus";; esac
 (cd ma680/source;MA680_MANIFEST="$corpus/$family/manifest.tsv" MA680_CAPTURE="$r/ma680/entries/$family" ../screen.test -test.v -test.run '^TestMA680ObservedPlanKeyLifetime$' -test.count=1)>"ma680/$family.log" 2>&1||status=1
done
exit "$status"
