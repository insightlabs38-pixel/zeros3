#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
ref="${1:?already attested audit/dot checkpoint}"
[[ "$ref" =~ ^[0-9a-f]{40}$ ]]
mkdir -p ma3364/raw
for p in --latest-owner --df99100-only --df103-only;do
 (
  echo "$p"
  set +e
  python3 run-tools/recover-df9798.py --overlay recovery-pack-audit/queue-inputs.json --overlay-ref "$ref" --plan-only "$p"
  rc=$?
  if [[ "$p" == --latest-owner ]];then [[ $rc == 0 || $rc == 2 ]];else [[ $rc == 0 ]];fi
 )
done >ma3364/raw/profile.log
cat ma3364/raw/profile.log
