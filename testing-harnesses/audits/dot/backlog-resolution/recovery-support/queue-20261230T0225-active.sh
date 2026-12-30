#!/usr/bin/env bash
set -uo pipefail
cd /tmp/zs-resume
run(){ local n=$1;shift;test ! -f "studies/$n/out/qualification.exit"||return 0;for st in build panel producer-update race-build race;do if test -f "studies/$n/out/$st.exit" && test "$(cat "studies/$n/out/$st.exit")" != 0;then echo "Preserve explicit failed $n $st";return 0;fi;done;bash "$@" || echo "Candidate $n unfinished/failed; preserve evidence and continue";}
run 4091 recovery-support/run-4091-native-git-frame-clear.sh
run 4095 recovery-support/run-4095-native-fasta-case-reference.sh
run 4098 recovery-support/run-4098-native-tabix-proof-reference.sh
run 4100 recovery-support/run-4100-after-4091-git-frame-gc-reference.sh
run 4099 recovery-support/run-4099-after-2895-native-tabix-bed.sh
