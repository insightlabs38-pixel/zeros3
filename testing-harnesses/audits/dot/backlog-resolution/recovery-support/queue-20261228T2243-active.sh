#!/usr/bin/env bash
set -uo pipefail
cd /tmp/zs-resume || exit 2
# Each wrapper acquires the shared native lock, verifies exact owner/dependency
# and skips terminal work. Launch only after checking the currently active worker.
for n in 3309 3310 3311 3312;do
 if test -f studies/$n/out/qualification.exit;then echo "Study $n terminal $(cat studies/$n/out/qualification.exit)";continue;fi
 if test -f studies/$n/out/build.exit && test "$(cat studies/$n/out/build.exit)" != 0;then echo "Study $n recorded build failure, preserve before correction";continue;fi
 case $n in
 3309) bash recovery-support/run-3309-after-2415.sh || true;;
 3310) if bash recovery-support/restore-airport-20261228T2243.sh;then bash recovery-support/run-3310-corrected-scope.sh || true;fi;;
 3311) bash recovery-support/run-3311-on-2501.sh || true;;
 3312) bash recovery-support/run-3312-file-reference.sh || true;;
 esac
done
