#!/usr/bin/env bash
set -uo pipefail
cd /tmp/zs-resume
run(){ local n=$1;shift;test ! -f "studies/$n/out/qualification.exit"||return 0;for st in build panel;do if test -f "studies/$n/out/$st.exit" && test "$(cat "studies/$n/out/$st.exit")" != 0;then echo "Preserve explicit failed $n $st";return 0;fi;done;bash "$@" || echo "Candidate $n unfinished/failed; preserve evidence and continue";}
run 4070 recovery-support/run-4070-native-cross-codec-normalized-reference.sh
run 4073 recovery-support/run-4073-native-orc-predictor-storage-reference.sh
run 4072 recovery-support/run-4072-native-orc-range-reconstruction-reference.sh
