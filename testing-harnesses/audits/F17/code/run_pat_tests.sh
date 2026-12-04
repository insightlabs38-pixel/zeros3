#!/bin/bash
# targeted optimizer suites on 89cf2f4 + patches/F17-research-pinfree.patch: default (start off) and ZEROS3_F17_PINFREE=1
cd /home/user/wt/pat
R='^(TestB6|TestB7|TestB10SpliceOptimize|TestAuthorityDeltaLifecycleAndReclaim|TestAuthorityBaseRetentionAfterNamespacePruning|TestAuthorityPlannerReusesPlansAndReverts|TestAuthorityPlannerRepGroupsExact|TestAuthorityWindowedDelta|TestAuthorityMixedLifecycle|TestAuthorityZN7BaseRetentionRevertAndFeature|TestAuthorityDefaultOrderKeepsNewestInCDC)'
go test -c -o /home/user/f17/bin/pat.test . || exit 1
for pf in 0 1; do
  echo "== ZEROS3_F17_PINFREE=$pf"
  ( cd /home/user/wt/pat && ZEROS3_F17_PINFREE=$pf /home/user/f17/bin/pat.test -test.run "$R" -test.count=1 -test.timeout 60m 2>&1 | grep -E '^(--- FAIL|FAIL|ok|PASS|panic)' ; echo "exit ${PIPESTATUS[0]}" )
done
