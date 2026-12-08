#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p lr359/tmp
export TMPDIR="$r/lr359/tmp" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB
df -T "$TMPDIR" >lr359/filesystem.txt
test -x ma696/screen.test
sha256sum ma696/screen.test >lr359/executable.sha256
test "$(cat lr359/acquire.exit)" = 0
for family in webpack eslint yaml spdx;do
 corpus=lr359;[ "$family" != spdx ]||corpus=lr337
 for mode in loose packed;do
  mkdir -p "lr359/capture/$family/$mode"
  (cd ma696/source;MA696_PACK="$mode" MA696_MANIFEST="$r/$corpus/corpus/$family/manifest.tsv" MA696_CAPTURE="$r/lr359/capture/$family/$mode" ../screen.test -test.v -test.run '^TestMA696PackedNativeLifecycle$')>"lr359/$family.$mode.log" 2>&1||true
 done
 if [ -f "lr359/capture/$family/packed/final.txt" ] && [ -f "lr359/capture/$family/loose/final.txt" ];then
  cmp "lr359/capture/$family/loose/final.txt" "lr359/capture/$family/packed/final.txt"
  cmp "lr359/capture/$family/loose/retained.txt" "lr359/capture/$family/packed/retained.txt"
  printf '%s complete\n' "$family" >>lr359/eligibility.log
 else printf '%s lifecycle_NOT_QUALIFIED_see_raw\n' "$family" >>lr359/eligibility.log
 fi
done
PYTHONPATH="$PWD/lr352" python3 lr359/confirm.py lr359/capture >lr359/matrix.log
