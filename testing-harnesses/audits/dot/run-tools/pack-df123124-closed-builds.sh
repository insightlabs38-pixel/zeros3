#!/bin/bash
# Capacity only. Run after published acceptance; never remove phase receipts.
set -euo pipefail
cd "$(dirname "$0")/.."
exec 7>resume-df123124-queue.lock; flock -w 2400 7
exec 8>resume-df103-current.lock; flock -w 2400 8
exec 9>native-stage-0329.lock; flock -w 2400 9
findmnt -no FSTYPE -T . | grep -qx ext4
for stage in ma4880 ma4886 ma4894 ma4896 ma4900; do
    python3 run-tools/pack-completed-test-binaries.py --lane linux-amd64 --lane linux-arm64 "$stage"
done
python3 run-tools/pack-completed-test-binaries.py --lane focus ma4896
python3 run-tools/pack-completed-test-binaries.py --lane stock-retire-binary ma4880 ma4896
python3 run-tools/pack-completed-test-binaries.py ma4900 ma4904
df -m .
