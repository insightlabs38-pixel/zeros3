#!/usr/bin/env bash
set -uo pipefail
cd /tmp/zs-resume
# Use only when the previously active worker is absent. Exact source
# dependencies and durable receipts govern resumption; one build at a time.
for n in 3466 3473 3474 3475 3478 3484 3487 3489 3491 3493 3496 3498 3501 3502 3504 3507 3509 3510 3513 3516 3517 3520 3522 3523 3525;do
 if test -f "studies/$n/out/qualification.exit";then continue;fi
 # A known explicit failed stage is evidence, not an invitation to rerun.
 failed=false;for stage in build panel producer-update race-build race;do if test -f "studies/$n/out/$stage.exit" && test "$(cat "studies/$n/out/$stage.exit")" != 0;then failed=true;fi;done
 if $failed;then echo "Preserved failed $n; continue unaffected queue";continue;fi
 # Check exact retained prefix before invoking a full runner manually if interrupted.
 if test -f "studies/$n/out/producer-update.exit" && test "$(cat "studies/$n/out/producer-update.exit")" = 0;then echo "Partial exact prefix $n: inspect resume-native-race-verified-20261229.sh before rerunning";continue;fi
 case "$n" in
  3466) bash recovery-support/run-3466-after-3464.sh ;;
  3473) bash recovery-support/run-3473-after-3455.sh ;;
  3474) bash recovery-support/run-3474-native-tar-view.sh ;;
  3475) bash recovery-support/run-3475-after-3474.sh ;;
  3478) bash recovery-support/run-3478-native-verity.sh ;;
  3484) bash recovery-support/run-3484-after-3478.sh ;;
  3487) bash recovery-support/run-3487-after-3455.sh ;;
  3489) bash recovery-support/run-3489-after-3474.sh ;;
  3491) bash recovery-support/run-3491-native-training-ref.sh ;;
  3493) bash recovery-support/run-3493-native-training-cut.sh ;;
  3496) bash recovery-support/run-3496-after-3466.sh ;;
  3498) bash recovery-support/run-3498-after-3478.sh ;;
  3501) bash recovery-support/run-3501-after-3478.sh ;;
  3502) bash recovery-support/run-3502-native-fsverity.sh ;;
  3504) bash recovery-support/run-3504-after-3478.sh ;;
  3507) bash recovery-support/run-3507-after-3451.sh ;;
  3509) bash recovery-support/run-3509-after-3507.sh ;;
  3510) bash recovery-support/run-3510-after-3507.sh ;;
  3513) bash recovery-support/run-3513-native-squashfs.sh ;;
  3516) bash recovery-support/run-3516-after-3513.sh ;;
  3517) bash recovery-support/run-3517-native-zero-ref.sh ;;
  3520) bash recovery-support/run-3520-after-3461.sh ;;
  3522) bash recovery-support/run-3522-native-lzma2-ref.sh ;;
  3523) bash recovery-support/run-3523-after-3513.sh ;;
  3525) bash recovery-support/run-3525-after-3523.sh ;;
 esac
 rc=$?;if test "$rc" != 0;then echo "Candidate $n exited $rc; preserve evidence and continue unaffected work";fi
done
