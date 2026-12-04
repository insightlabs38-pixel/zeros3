#!/usr/bin/env bash
set -euo pipefail
repo=$1; go=$2; scratch=$3
here=$(cd "$(dirname "$0")" && pwd)
pin=133703d6d8a8d7c6c6eccf4218b88877ae15ab36
export GOMAXPROCS=4
w="$scratch/ma9-wide"
git -C "$repo" worktree add -q --detach "$w" "$pin"
(
 cd "$w"
 p="$here/../patches/wide.patch"
 git apply --check "$p"; git apply "$p"
 sha256sum zeros3.go
 cp "$here/ma9_test.go" "$here/ma9_opengc_test.go" .
 "$go" test -c -o "$scratch/bin/ma9-wide.test"
 qlog="$scratch/raw/test-wide.log"
 rc=0
 "$scratch/bin/ma9-wide.test" -test.v -test.run '^(TestMA9ReplayModes|TestMA9NativePageLookup|TestJournal_MultiFrameReplay|TestFB01CleanJournalReopensUnchanged|TestFB01RWatermarkLifecycle|TestP3_JournalApplyErrorYieldsToJournalError|TestNSPageRejectsMalformedStructure|TestNamespaceGenerationAgainstModel|TestNamespaceGenerationOpensLazily|TestOrdinaryOpenUsesNamespaceCheckpoint)$' > "$qlog" 2>&1 || rc=$?
 cat "$qlog"
 if [[ $rc != 0 ]]; then
  [[ $(grep -c '^--- FAIL:' "$qlog") -eq 1 ]] &&
   grep -q '^--- FAIL: TestOrdinaryOpenUsesNamespaceCheckpoint ' "$qlog" &&
   grep -q 'suffix open: gen true' "$qlog"
 fi
) > "$scratch/raw/qual-wide.log" 2>&1
bash "$here/ab.sh" "$scratch" wide
python3 "$here/summarize.py" "$scratch/raw" > "$scratch/raw/summary.tsv"
