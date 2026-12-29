#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
# Resume only after confirming the previous native worker no longer runs.
# The exact published active-inputs manifest and qualification receipts
# determine the next obligation, not elapsed time or historical messages.
for n in 3455 3459 3461 3462 3464 3466;do
 if test -f "studies/$n/out/qualification.exit";then continue;fi
 case "$n" in
  3455) bash recovery-support/run-3455-after-3451.sh ;;
  3459) bash recovery-support/run-3459-after-3451.sh ;;
  3461) bash recovery-support/run-3461-after-3459.sh ;;
  3462) bash recovery-support/run-3462-after-3451.sh ;;
  3464) bash recovery-support/run-3464-native-erofs-writer.sh ;;
  3466) bash recovery-support/run-3466-after-3464.sh ;;
 esac
done
