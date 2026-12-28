#!/usr/bin/env bash
set -uo pipefail
cd /tmp/zs-resume || exit 2
for n in 3328 3329;do
 if test -f studies/$n/out/qualification.exit;then echo "Study $n terminal $(cat studies/$n/out/qualification.exit)";continue;fi
 if test -f studies/$n/out/build.exit && test "$(cat studies/$n/out/build.exit)" != 0;then echo "Study $n recorded build failure; preserve before correction";continue;fi
 case $n in
 3328) bash recovery-support/run-3328-after-3326.sh || true;;
 3329) bash recovery-support/run-3329-after-3328.sh || true;;
 esac
done
