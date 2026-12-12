#!/bin/bash
# usage: trace.sh <fixture> <N> <reps> <out.jsonl>  (interleaved arms, A/A copy of cand)
fx=$1; n=$2; reps=$3; out=$4
[ -d $fx ] || ZEROS3_DF82_LAB=1 DF82_N=$n DF82_FIXTURE=$fx DF82_ARM=cand /tmp/claude-0/lab.test -test.run TestDF82LabTrace -test.timeout 120m >/dev/null 2>&1
for r in $(seq $reps); do for arm in base cand cand2; do
  a=$arm; [ $arm = cand2 ] && a=cand
  ZEROS3_DF82_LAB=1 DF82_N=$n DF82_FIXTURE=$fx DF82_ARM=$a DF82_ORACLE=1 /tmp/claude-0/lab.test -test.run TestDF82LabTrace -test.v -test.timeout 120m 2>&1 | grep -E 'DF82ROW|FAIL|panic' | sed "s/DF82ROW //; s/\"Arm\":\"$a\"/\"Arm\":\"$arm\",\"Rep\":$r/" >> $out
done; done
