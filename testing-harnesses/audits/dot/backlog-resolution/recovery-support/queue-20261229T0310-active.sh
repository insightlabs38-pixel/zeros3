#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
# Use only after confirming the previous execution session is gone and
# verifying the authoritative audit/dot active-input manifest. One native
# build at a time. Existing successful receipts are not repeated.
for n in 3451 3452 3455 3459 3461 3462;do
 if test -f "studies/$n/out/qualification.exit";then continue;fi
 case "$n" in
  3451) bash recovery-support/run-3451-native-erofs.sh ;;
  3452) bash recovery-support/run-3452-after-3449.sh ;;
  3455) bash recovery-support/run-3455-after-3451.sh ;;
  3459) bash recovery-support/run-3459-after-3451.sh ;;
  3461) bash recovery-support/run-3461-after-3459.sh ;;
  3462) bash recovery-support/run-3462-after-3451.sh ;;
 esac
done
