#!/usr/bin/env bash
set -uo pipefail
cd /tmp/zs-resume || exit 2
n=3337
if test -f studies/$n/out/qualification.exit;then echo "Study $n terminal $(cat studies/$n/out/qualification.exit)";exit 0;fi
if test -f studies/$n/out/build.exit && test "$(cat studies/$n/out/build.exit)" != 0;then echo "Study $n recorded build failure; preserve before correction";exit 0;fi
bash recovery-support/restore-raw3337.sh && bash recovery-support/run-3337-native-planes.sh
