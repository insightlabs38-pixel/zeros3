#!/bin/bash
# run.sh ARM DIR NAMES BASE KEEP STEPS OUT: one Broad run (S: scratch directory; NAMES: num, hash or word)
rm -f $S/out/$7.jsonl; LAB_ARM=$1 LAB_DIR=$S/c/$2 LAB_NAMES=$3 LAB_BASE=$4 LAB_KEEP=$5 LAB_STEPS=$6 LAB_OUT=$S/out/$7.jsonl timeout ${LIMIT:-300} $S/bin/lab-$1 -test.run Broad$ -test.v 2>&1 | grep -v '^===\|PASS'
