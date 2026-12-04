#!/bin/bash
S=/tmp/claude-0/s/109497720961/scratchpad/q1/ab; cd /home/user/zeros3
RE=$(cat $S/run.re)
one() { # one NAME RUNNER JOBS
  rm -rf $S/cache-$1; "$2" -mode normal -fresh -jobs $3 -run "$RE" -cache $S/cache-$1 -costs /home/user/zeros3/testing-harnesses/z4/t1/costs-normal.json -need-disk /tmp=1 >/dev/null 2>&1
  "$2" -mode normal -fresh -jobs $3 -run "$RE" -cache $S/cache-$1 -costs /home/user/zeros3/testing-harnesses/z4/t1/costs-normal.json -evidence $S/ev-$1.json > $S/out-$1.txt 2>&1 &
  p=$!; python3 -I $S/sample.py $p $S/samp-$1.json; wait $p; echo "$1 exit $?" >> $S/done.txt
}
one old4 $S/../old/t1run-old 4
one new4 $S/t1run-new 4
one new2 $S/t1run-new 2
one new1 $S/t1run-new 1
echo ALLDONE >> $S/done.txt
