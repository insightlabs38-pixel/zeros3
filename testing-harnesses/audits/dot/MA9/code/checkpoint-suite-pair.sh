#!/usr/bin/env bash
set -euo pipefail
bin=$1; out=$2
printf 'trial\tvariant\texit\n'
for i in {1..10}; do
 variants=(base compare)
 if ((i%2==0)); then variants=(compare base); fi
 for v in "${variants[@]}"; do
  rc=0
  "$bin/ma9-$v.test" -test.v -test.run '^(TestMA9ReplayModes|TestMA9NativePageLookup|TestJournal_MultiFrameReplay|TestFB01CleanJournalReopensUnchanged|TestFB01RWatermarkLifecycle|TestP3_JournalApplyErrorYieldsToJournalError|TestNSPageRejectsMalformedStructure|TestNamespaceGenerationAgainstModel|TestNamespaceGenerationOpensLazily|TestOrdinaryOpenUsesNamespaceCheckpoint)$' > "$out/suite-$v-$i.log" 2>&1 || rc=$?
  printf '%s\t%s\t%s\n' "$i" "$v" "$rc"
 done
done
