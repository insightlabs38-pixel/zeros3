#!/bin/bash
set -euo pipefail
for ((i=0;i<240;i++)); do
 if grep -qx PASS raw/joint-policy.log 2>/dev/null; then break; fi
 if grep -qE '^FAIL|build failed' raw/joint-policy.log 2>/dev/null; then exit 3; fi
 sleep 2
done
grep -qx PASS raw/joint-policy.log
if grep -q 'PASS: TestLR30SparsePilot' raw/joint-policy.log;then exit 0;fi
cp code/sparse_policy_test.go full/
(cd full;go test -v -count=1 -timeout 10m -run '^TestLR30SparsePilot$' .) >raw/sparse-policy.log 2>&1
