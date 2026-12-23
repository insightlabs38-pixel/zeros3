#!/bin/bash
# t.sh MODE NAME REGEX : one lane of the prebuilt root test binary; MODE normal|retire
S=${S:?scratch directory}
[ "$1" = retire ] && export ZEROS3_G1_RETIRE_ALL=1
t0=$(date +%s); TMPDIR=$S/tmp ${T:-$S/root.test} -test.v -test.timeout 600s -test.run "$3" > $S/t/$1-$2.log 2>&1; r=$?
echo "$1 $2 exit $r pass $(grep -c '^--- PASS' $S/t/$1-$2.log) fail $(grep -c '^--- FAIL' $S/t/$1-$2.log) skip $(grep -c '^--- SKIP' $S/t/$1-$2.log) $(( $(date +%s)-t0 ))s"; grep '^--- FAIL' $S/t/$1-$2.log; grep '^--- SKIP' $S/t/$1-$2.log | head -5
