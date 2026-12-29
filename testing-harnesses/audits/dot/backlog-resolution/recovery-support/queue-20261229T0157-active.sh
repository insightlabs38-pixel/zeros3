#!/usr/bin/env bash
set -uo pipefail
cd /tmp/zs-resume || exit 2
for n in 3411 3413;do
 if test -f studies/$n/out/qualification.exit;then echo "Study $n terminal $(cat studies/$n/out/qualification.exit)";continue;fi
 if test -f studies/$n/out/build.exit && test "$(cat studies/$n/out/build.exit)" != 0;then echo "Study $n recorded build failure; preserve before correction";continue;fi
 if test "$n" = 3411;then bash recovery-support/run-3411-after-3405.sh || true;else bash recovery-support/run-3413-targeted-interop.sh || true;fi
done
