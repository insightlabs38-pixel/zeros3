#!/usr/bin/env bash
set -uo pipefail
cd /tmp/zs-resume || exit 2
for n in 3339 3340;do
 if test -f studies/$n/out/qualification.exit;then echo "Study $n terminal $(cat studies/$n/out/qualification.exit)";continue;fi
 if test -f studies/$n/out/build.exit && test "$(cat studies/$n/out/build.exit)" != 0;then echo "Study $n recorded build failure; preserve before correction";continue;fi
 case $n in
 3339) bash recovery-support/restore-raw3337.sh && bash recovery-support/run-3339-native-planes.sh || true;;
 3340) bash recovery-support/run-3340-after-3339.sh || true;;
 esac
done
