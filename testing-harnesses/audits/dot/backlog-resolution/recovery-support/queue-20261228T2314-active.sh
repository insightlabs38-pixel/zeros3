#!/usr/bin/env bash
set -uo pipefail
cd /tmp/zs-resume || exit 2
# Check the shared native lock before invoking; each individual wrapper holds
# the lock and skips terminal results. A dependency not qualified is not a
# reason to repeat its previous build or block independent work.
for n in 3317 3321 3320;do
 if test -f studies/$n/out/qualification.exit;then echo "Study $n terminal $(cat studies/$n/out/qualification.exit)";continue;fi
 if test -f studies/$n/out/build.exit && test "$(cat studies/$n/out/build.exit)" != 0;then echo "Study $n recorded build failure; retain before correction";continue;fi
 case $n in
 3317) bash recovery-support/run-3317-after-3312.sh || true;;
 3321) bash recovery-support/run-3321-annotation-description.sh || true;;
 3320) bash recovery-support/run-3320-after-3317.sh || true;;
 esac
done
