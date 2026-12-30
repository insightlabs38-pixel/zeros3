#!/usr/bin/env bash
set -uo pipefail
cd /tmp/zs-resume
run(){ local n=$1;shift;test ! -f "studies/$n/out/qualification.exit"||return 0;for st in build panel producer-update race-build race;do if test -f "studies/$n/out/$st.exit" && test "$(cat "studies/$n/out/$st.exit")" != 0;then echo "Preserve explicit failed $n $st";return 0;fi;done;bash "$@" || echo "Candidate $n unfinished/failed; preserve evidence and continue";}
run 4076 recovery-support/run-4076-after-4051-native-orc-integer.sh
run 4078 recovery-support/run-4078-native-orc-overlap-predictor-reference.sh
run 4080 recovery-support/run-4080-after-4076-native-orc-integer-cli.sh
