#!/usr/bin/env bash
set -uo pipefail
cd /tmp/zs-resume || exit 2
for n in 3342 3344 3347 3350;do
 if test -f studies/$n/out/qualification.exit;then echo "Study $n terminal $(cat studies/$n/out/qualification.exit)";continue;fi
 if test -f studies/$n/out/build.exit && test "$(cat studies/$n/out/build.exit)" != 0;then echo "Study $n recorded build failure; preserve before correction";continue;fi
 case $n in
 3342) bash recovery-support/run-3342-after-3339.sh || true;;
 3344) bash recovery-support/run-3344-native-shuffle.sh || true;;
 3347) bash recovery-support/run-3347-native-sparse.sh || true;;
 3350) bash recovery-support/run-3350-native-sparse-archive.sh || true;;
 esac
done
