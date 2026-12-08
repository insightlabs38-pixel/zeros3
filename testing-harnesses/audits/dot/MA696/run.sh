#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma696/tmp
avail=$(df -B1 --output=avail "$r"|tail -1);test "$avail" -ge $((2300*1024*1024)) || exit 4
export TMPDIR="$r/ma696/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma696/filesystem.txt
(cd ma696/source;go test -c -o ../screen.test)>ma696/compile.log 2>&1
rc=0
for f in typebox vuecore babel svelte;do
 corpus=lr337; if [[ "$f" == babel || "$f" == svelte ]];then corpus=lr339;fi
 for mode in loose packed;do
  mkdir -p "ma696/capture/$f/$mode"
  (cd ma696/source;MA696_PACK="$mode" MA696_MANIFEST="$r/$corpus/corpus/$f/manifest.tsv" MA696_CAPTURE="$r/ma696/capture/$f/$mode" ../screen.test -test.v -test.run '^TestMA696PackedNativeLifecycle$')>"ma696/$f.$mode.log" 2>&1||rc=1
 done
 for x in retained final;do
  cmp "ma696/capture/$f/loose/$x.txt" "ma696/capture/$f/packed/$x.txt" >>ma696/compare.log 2>&1||rc=1
 done
done
exit "$rc"
