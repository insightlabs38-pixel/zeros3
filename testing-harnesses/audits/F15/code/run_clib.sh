#!/bin/bash
# F15 CLIB battery: each configuration is encoded by one process and decoded by a separate fresh process
# that reads only the three serialized files. Usage: run_clib.sh <clib.test> <panel> <workdir> <rows.jsonl>
T=$1; P=$2; W=$3; OUT=$4
run() { # family lib train code
  d=$W/$1-$2-$3-$4
  F15_CORPUS=$P F15_FAMILY=$1 F15_LIB=$2 F15_TRAIN=$3 F15_CODE=$4 F15_DIR=$d F15_OUT=$OUT $T -test.run 'TestF15ClibEncode$' >/dev/null 2>&1 || echo "ENCODE FAIL $d" >> $OUT.err
  F15_DIR=$d F15_OUT=$OUT $T -test.run 'TestF15ClibDecode$' >/dev/null 2>&1 || echo "DECODE FAIL $d" >> $OUT.err
  rm -f $d/recs.zcr  # keep the run's library and index only; the rows hold the sizes
}
for f in jsonA npmA binA; do
  for b in 0 32768 131072 1048576 4194304; do run $f $b all all; done
  run $f 0 all odd; run $f 32768 odd odd
  for b in 32768 1048576 4194304; do run $f $b even odd; done
  run $f 0 all q4; run $f 32768 q4 q4
  for q in q2 q3 q4; do run $f 1048576 q1 $q; done
  run $f 1048576 upto3 q4
done
for f in ts-js esb-elf; do
  for b in 1048576 16777216; do run $f $b all all; done
  run $f 0 all q4; run $f 32768 q4 q4
  for b in 1048576 4194304 16777216; do run $f $b upto3 q4; done
done
echo CLIB-DONE >> $OUT.err
