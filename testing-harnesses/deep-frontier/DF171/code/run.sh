#!/bin/bash
# run.sh ARM DIR BASE KEEP STEPS PKGS OUT: one Broad run (S: scratch directory)
rm -f $S/out/$7.jsonl; LAB_ARM=$1 LAB_DIR=$S/c/$2 LAB_BASE=$3 LAB_KEEP=$4 LAB_STEPS=$5 LAB_PKGS=${6:-0} LAB_OUT=$S/out/$7.jsonl timeout ${LIMIT:-115} $S/bin/lab-$1 -test.run Broad$ -test.v 2>&1 | grep -v '^===\|PASS'
