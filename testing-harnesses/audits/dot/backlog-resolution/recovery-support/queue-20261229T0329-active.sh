#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
# Execute only after verifying prior worker is no longer running and
# the authoritative exact active-input manifest has been restored.
for n in 3461 3462 3464 3466 3473 3474 3475;do
 if test -f "studies/$n/out/qualification.exit";then continue;fi
 case "$n" in
  3461) bash recovery-support/run-3461-after-3459.sh ;;
  3462) bash recovery-support/run-3462-after-3451.sh ;;
  3464) bash recovery-support/run-3464-native-erofs-writer.sh ;;
  3466) bash recovery-support/run-3466-after-3464.sh ;;
  3473) bash recovery-support/run-3473-after-3455.sh ;;
  3474) bash recovery-support/run-3474-native-tar-view.sh ;;
  3475) bash recovery-support/run-3475-after-3474.sh ;;
 esac
done
