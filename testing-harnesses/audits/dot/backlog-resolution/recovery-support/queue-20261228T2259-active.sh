#!/usr/bin/env bash
set -uo pipefail
cd /tmp/zs-resume || exit 2
for n in 3314 3315 3316;do
 if test -f studies/$n/out/qualification.exit;then echo "Study $n terminal $(cat studies/$n/out/qualification.exit)";continue;fi
 if test -f studies/$n/out/build.exit && test "$(cat studies/$n/out/build.exit)" != 0;then echo "Study $n recorded build failure; retain before correction";continue;fi
 case $n in
 3314) bash recovery-support/run-3314-after-2501.sh || true;;
 3315) bash recovery-support/run-3315-after-3312.sh || true;;
 3316) bash recovery-support/run-3316-finite-vector.sh || true;;
 esac
done
