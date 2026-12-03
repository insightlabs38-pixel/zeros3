#!/bin/bash
# F15 holdout CLIB runs, frozen in HOLDOUT.md (candidates 2 and 3). Same encode/fresh-process decode as
# run_clib.sh. Usage: run_clib_holdout.sh <clib.test> <panel> <workdir> <rows.jsonl>
T=$1; P=$2; W=$3; OUT=$4
run() { # family lib train code
  d=$W/$1-$2-$3-$4
  F15_CORPUS=$P F15_FAMILY=$1 F15_LIB=$2 F15_TRAIN=$3 F15_CODE=$4 F15_DIR=$d F15_OUT=$OUT $T -test.run 'TestF15ClibEncode$' >/dev/null 2>&1 || echo "ENCODE FAIL $d" >> $OUT.err
  F15_DIR=$d F15_OUT=$OUT $T -test.run 'TestF15ClibDecode$' >/dev/null 2>&1 || echo "DECODE FAIL $d" >> $OUT.err
  rm -f $d/recs.zcr
}
for f in npmB jsonB binB; do   # candidate 2
  run $f 1048576 upto3 q4; run $f 0 all q4; run $f 32768 q4 q4
done
for f in can-json rollup-node; do
  for b in 1048576 16777216; do run $f $b upto3 q4; done
  run $f 0 all q4; run $f 32768 q4 q4
done
for f in npmB jsonB binB can-json rollup-node; do   # candidate 3
  for b in 32768 1048576; do run $f $b all all; done
done
echo CLIB-HOLDOUT-DONE >> $OUT.err
