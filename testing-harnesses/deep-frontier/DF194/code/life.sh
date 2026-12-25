#!/bin/bash
# life.sh ARM NAME SET FAM:RULE:DAYS...  lifecycle store kept in $S/st/ARM-NAME
arm=$1 n=$2 set=$3; shift 3; sp=$(for x in "$@"; do printf "%s/c/%s/%s," $S $set $x; done)
rm -rf $S/st/$arm-$n
LAB_OPT=${OPT:-1} LAB_ARM=$arm LAB_MIX=$n LAB_STORE=$S/st/$arm-$n LAB_DIRS=${sp%,} LAB_OUT=$S/life.jsonl TMPDIR=$S/tmp timeout 3500 $S/bin/lab-$arm -test.timeout 58m -test.run 'Life$' > $S/run-$arm-$n.txt 2>&1 || { echo "$arm $n FAILED"; tail -5 $S/run-$arm-$n.txt; }
