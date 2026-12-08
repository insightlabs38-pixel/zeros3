#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma678/tmp ma678/entries
avail=$(df -B1 --output=avail "$r" | tail -1);test "$avail" -ge $((2300*1024*1024)) || exit 4
export TMPDIR="$r/ma678/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma678/filesystem.txt
(cd ma678/source;go test -c -o ../screen.test)>ma678/compile.log 2>&1
for family in typebox vuecore babel svelte;do
 case "$family" in typebox|vuecore) corpus="$r/lr337/corpus";; *) corpus="$r/lr339/corpus";; esac
 (cd ma678/source;MA678_MANIFEST="$corpus/$family/manifest.tsv" MA678_CAPTURE="$r/ma678/entries/$family" ../screen.test -test.v -test.run '^TestMA678CaptureNativePlanEntries$' -test.count=1)>"ma678/$family.log" 2>&1
done
