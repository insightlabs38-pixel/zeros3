#!/usr/bin/env bash
set -euo pipefail
repo=$1; go=$2; scratch=$3; mode=${4:-test}
here=$(cd "$(dirname "$0")" && pwd)
pin=133703d6d8a8d7c6c6eccf4218b88877ae15ab36
export GOMAXPROCS=4
mkdir -p "$scratch/raw" "$scratch/bin"
for v in base opengc buffer borrow compare keys wide; do
 w="$scratch/ma9-$v"
 git -C "$repo" worktree add --quiet --detach "$w" "$pin"
 (
  cd "$w"
  if [[ $v != base ]]; then
   p="$here/../patches/$v.patch"
   if [[ $mode == prepare ]]; then
    python3 "$here/variants.py" "$v"
    "$(dirname "$go")/gofmt" -w zeros3.go
    git diff -- zeros3.go > "$p"
   else
    git apply --check "$p"; git apply "$p"
   fi
  fi
  sha256sum zeros3.go
  if [[ $mode != prepare ]]; then
   cp "$here/ma9_test.go" "$here/ma9_opengc_test.go" .
   "$go" test -c -o "$scratch/bin/ma9-$v.test"
   case "$v" in
    base|opengc)
     code=0
     "$scratch/bin/ma9-$v.test" -test.v -test.run '^TestMA9OverlappingOpensRestoreGOGC$' > "$scratch/raw/gc-$v.log" 2>&1 || code=$?
     if [[ $v == opengc ]]; then
      [[ $code -eq 0 ]] || exit 1; grep -q '^PASS$' "$scratch/raw/gc-$v.log"
     else
      [[ $code -eq 1 ]] || exit 1; grep -q 'got 400/123/400' "$scratch/raw/gc-$v.log"
     fi
    ;;
   esac
   qlog="$scratch/raw/test-$v.log"
   rc=0
   "$scratch/bin/ma9-$v.test" -test.v -test.run '^(TestMA9ReplayModes|TestMA9NativePageLookup|TestJournal_MultiFrameReplay|TestFB01CleanJournalReopensUnchanged|TestFB01RWatermarkLifecycle|TestP3_JournalApplyErrorYieldsToJournalError|TestNSPageRejectsMalformedStructure|TestNamespaceGenerationAgainstModel|TestNamespaceGenerationOpensLazily|TestOrdinaryOpenUsesNamespaceCheckpoint)$' > "$qlog" 2>&1 || rc=$?
   cat "$qlog"
   if [[ $rc != 0 ]]; then
    [[ $(grep -c '^--- FAIL:' "$qlog") -eq 1 ]] &&
     grep -q '^--- FAIL: TestOrdinaryOpenUsesNamespaceCheckpoint ' "$qlog" &&
     grep -q 'suffix open: gen true' "$qlog"
   fi
  fi
 ) > "$scratch/raw/qual-$v.log" 2>&1
done
if [[ $mode == prepare ]]; then exit; fi
bash "$here/checkpoint-pair.sh" "$scratch/bin" "$scratch/raw" > "$scratch/raw/open-paired.tsv"
bash "$here/checkpoint-suite-pair.sh" "$scratch/bin" "$scratch/raw" > "$scratch/raw/suite-paired.tsv"
bash "$here/ab.sh" "$scratch"
python3 "$here/summarize.py" "$scratch/raw" > "$scratch/raw/summary.tsv"
