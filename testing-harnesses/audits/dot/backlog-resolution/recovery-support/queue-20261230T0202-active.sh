#!/usr/bin/env bash
set -uo pipefail
cd /tmp/zs-resume
run(){ local n=$1;shift;test ! -f "studies/$n/out/qualification.exit"||return 0;for st in build panel producer-update race-build race;do if test -f "studies/$n/out/$st.exit" && test "$(cat "studies/$n/out/$st.exit")" != 0;then echo "Preserve explicit failed $n $st";return 0;fi;done;bash "$@" || echo "Candidate $n unfinished/failed; preserve evidence and continue";}
run 4081 recovery-support/run-4081-after-4076-native-orc-integer-batch.sh
run 4083 recovery-support/run-4083-native-git-frame-retention-reference.sh
run 4084 recovery-support/run-4084-after-4076-native-orc-integer-cli.sh
if test ! -f studies/4087/out/external.exit;then bash recovery-support/run-4087-native-orc-zarr-dual-access-reference.sh || echo "Preserve failed/unfinished dual access reference";fi
