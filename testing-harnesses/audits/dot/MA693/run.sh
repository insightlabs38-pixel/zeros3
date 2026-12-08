#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma693/tmp
avail=$(df -B1 --output=avail "$r"|tail -1);test "$avail" -ge $((2300*1024*1024)) || exit 4
export TMPDIR="$r/ma693/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma693/filesystem.txt
(cd ma693/source;go test -c -o ../screen.test)>ma693/compile.log 2>&1
rc=0
for f in typebox vuecore babel svelte;do
 for mode in loose packed;do
  mkdir -p "ma693/capture/$f/$mode"
  (cd ma693/source;MA693_PACK="$mode" MA693_MANIFEST="$r/lr337/corpus/$f/manifest.tsv" MA693_CAPTURE="$r/ma693/capture/$f/$mode" ../screen.test -test.v -test.run '^TestMA693PackedNativeLifecycle$')>"ma693/$f.$mode.log" 2>&1||rc=1
 done
 for x in retained final;do
  cmp "ma693/capture/$f/loose/$x.txt" "ma693/capture/$f/packed/$x.txt" >>ma693/compare.log 2>&1||rc=1
 done
done
exit "$rc"
