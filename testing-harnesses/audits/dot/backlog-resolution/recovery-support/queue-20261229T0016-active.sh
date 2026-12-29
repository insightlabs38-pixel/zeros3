#!/usr/bin/env bash
set -uo pipefail
cd /tmp/zs-resume || exit 2
for n in 3347 3350 3354 3355;do
 if test -f studies/$n/out/qualification.exit;then echo "Study $n terminal $(cat studies/$n/out/qualification.exit)";if test "$n" = 3354 && test "$(cat studies/$n/out/qualification.exit)" = 0;then bash recovery-support/finish-3354-external.sh || true;fi;continue;fi
 if test -f studies/$n/out/build.exit && test "$(cat studies/$n/out/build.exit)" != 0;then echo "Study $n recorded build failure; preserve before correction";continue;fi
 case $n in
 3347) bash recovery-support/run-3347-native-sparse.sh || true;;
 3350) bash recovery-support/run-3350-native-sparse-archive.sh || true;;
 3354) bash recovery-support/run-3354-after-3350.sh || true;;
 3355) bash recovery-support/run-3355-vector-page-query.sh || true;;
 esac
done
