#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
# Resume only after verifying previous worker is gone and current exact
# active-input manifest is restored. Keep independent native lanes serial.
for n in 3464 3466 3473 3474 3475 3478 3481 3484;do
 if test -f "studies/$n/out/qualification.exit";then continue;fi
 case "$n" in
  3464) bash recovery-support/run-3464-native-erofs-writer.sh ;;
  3466) bash recovery-support/run-3466-after-3464.sh ;;
  3473) bash recovery-support/run-3473-after-3455.sh ;;
  3474) bash recovery-support/run-3474-native-tar-view.sh ;;
  3475) bash recovery-support/run-3475-after-3474.sh ;;
  3478) bash recovery-support/run-3478-native-verity.sh ;;
  3481) bash recovery-support/run-3481-after-3478.sh ;;
  3484) bash recovery-support/run-3484-after-3478.sh ;;
 esac
done
