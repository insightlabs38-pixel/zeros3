#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma695/tmp
avail=$(df -B1 --output=avail "$r"|tail -1);test "$avail" -ge $((2300*1024*1024)) || exit 4
export TMPDIR="$r/ma695/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma695/filesystem.txt
(cd ma695/source;go test -c -o ../screen.test)>ma695/compile.log 2>&1
rc=0
for f in typebox vuecore babel svelte;do
 corpus=lr337; if [[ "$f" == babel || "$f" == svelte ]];then corpus=lr339;fi
 for mode in loose R RE;do
  mkdir -p "ma695/capture/$f/$mode"
  (cd ma695/source;MA695_PACK="$mode" MA695_MANIFEST="$r/$corpus/corpus/$f/manifest.tsv" MA695_CAPTURE="$r/ma695/capture/$f/$mode" ../screen.test -test.v -test.run '^TestMA695PackedNativeLifecycle$')>"ma695/$f.$mode.log" 2>&1||rc=1
 done
 for mode in R RE;do
 for x in retained final;do
  cmp "ma695/capture/$f/loose/$x.txt" "ma695/capture/$f/$mode/$x.txt" >>ma695/compare.log 2>&1||rc=1
 done
done
done
exit "$rc"
