#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma694/tmp
avail=$(df -B1 --output=avail "$r"|tail -1);test "$avail" -ge $((2300*1024*1024)) || exit 4
export TMPDIR="$r/ma694/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma694/filesystem.txt
(cd ma694/source;go test -c -o ../screen.test)>ma694/compile.log 2>&1
rc=0
for f in typebox vuecore babel svelte;do
 corpus=lr337; if [[ "$f" == babel || "$f" == svelte ]];then corpus=lr339;fi
 for mode in loose packed;do
  mkdir -p "ma694/capture/$f/$mode"
  (cd ma694/source;MA694_PACK="$mode" MA694_MANIFEST="$r/$corpus/corpus/$f/manifest.tsv" MA694_CAPTURE="$r/ma694/capture/$f/$mode" ../screen.test -test.v -test.run '^TestMA694PackedNativeLifecycle$')>"ma694/$f.$mode.log" 2>&1||rc=1
 done
 for x in retained final;do
  cmp "ma694/capture/$f/loose/$x.txt" "ma694/capture/$f/packed/$x.txt" >>ma694/compare.log 2>&1||rc=1
 done
done
exit "$rc"
