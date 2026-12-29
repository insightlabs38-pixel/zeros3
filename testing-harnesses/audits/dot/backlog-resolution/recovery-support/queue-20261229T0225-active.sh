#!/usr/bin/env bash
set -uo pipefail
cd /tmp/zs-resume || exit 2
for n in 3425 3428 3429;do
 if test -f studies/$n/out/qualification.exit;then echo "Study $n terminal $(cat studies/$n/out/qualification.exit)";continue;fi
 if test -f studies/$n/out/build.exit && test "$(cat studies/$n/out/build.exit)" != 0;then echo "Study $n recorded build failure; preserve before correction";continue;fi
 case $n in 3425) bash recovery-support/run-3425-after-3422.sh || true;;3428) bash recovery-support/run-3428-after-3413.sh || true;;3429) bash recovery-support/run-3429-after-3409.sh || true;;esac
done
