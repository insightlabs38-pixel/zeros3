#!/usr/bin/env bash
set -uo pipefail
cd /tmp/zs-resume || exit 2
for n in 3355 3356 3362;do
 if test -f studies/$n/out/qualification.exit;then echo "Study $n terminal $(cat studies/$n/out/qualification.exit)";continue;fi
 if test -f studies/$n/out/build.exit && test "$(cat studies/$n/out/build.exit)" != 0;then echo "Study $n recorded build failure; preserve before correction";continue;fi
 case $n in
 3355) bash recovery-support/run-3355-vector-page-query.sh || true;;
 3356) bash recovery-support/run-3356-after-3350.sh || true;;
 3362) bash recovery-support/run-3362-native-vhd.sh || true;;
 esac
done
