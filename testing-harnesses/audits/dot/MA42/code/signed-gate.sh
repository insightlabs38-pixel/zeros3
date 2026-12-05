#!/bin/bash
set -euo pipefail
for ((i=0;i<200;i++)); do
 if grep -Eq '^[a-f0-9]{64}  zeros3.go$' raw/qualify.log 2>/dev/null; then break; fi
 if grep -qE '^FAIL|build failed' raw/qualify.log 2>/dev/null; then exit 3; fi
 sleep 2
done
grep -Eq '^[a-f0-9]{64}  zeros3.go$' raw/qualify.log
cp code/signed_git_test.go full/
(cd full; go test -count=1 -v -timeout 5m -run '^TestMA42SignedGit$' .) >raw/signed.log 2>&1
