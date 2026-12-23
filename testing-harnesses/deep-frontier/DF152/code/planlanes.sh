#!/bin/bash
# planlanes.sh DIR: the tests listed in DIR/lane.* (planner results under a policy without read prices), both modes, four at a time; $BIN
d=$1; for m in 0 1; do for l in $d/lane.a?; do echo "$m $l"; done; done | xargs -P4 -L1 bash -c 'p="^($(paste -sd"|" $1))\$"; [ $0 = 1 ] && export ZEROS3_G1_RETIRE_ALL=1; s=$(date +%s); timeout 560 $BIN -test.run "$p" -test.v > $1-$0.txt 2>&1; echo "mode=$0 $(basename $1) exit=$? $(($(date +%s)-s)) s pass=$(grep -c "^--- PASS" $1-$0.txt) skip=$(grep -c "^--- SKIP" $1-$0.txt) fail=$(grep -c "^--- FAIL" $1-$0.txt)"' > $d/summary
