#!/bin/bash
set -euo pipefail
for ((i=0;i<180;i++)); do
 if grep -qx PASS raw/mixed-proof.log 2>/dev/null; then break; fi
 if grep -qE '^FAIL|build failed' raw/mixed-proof.log 2>/dev/null; then exit 3; fi
 sleep 2
done
grep -qx PASS raw/mixed-proof.log
cp code/geometry_policy_test.go full/
(cd full; go test -v -count=1 -timeout 10m -run '^TestLR30GeometryPolicy$' .) >raw/geometry-policy.log 2>&1
