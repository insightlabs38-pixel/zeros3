#!/bin/bash
# run.sh OUT SET "ARMS" "FAMILIES" [LAB_X=..]: one lab run per arm and family, one at a time; prints the end rows
o=$1 set=$2 arms=$3 fams=$4; shift 4
for f in $fams; do for a in $arms; do
 env "$@" LAB_ARM=$a LAB_DIR=$S/c/$set/$f LAB_OUT=$o $S/bin/lab-$a -test.timeout 9m -test.run 'TestDF159Life$' > $S/run-$$.txt 2>&1 || { echo "$a $f FAILED"; tail -c 200 $S/run-$$.txt; }
grep ^RENT $S/run-$$.txt; done; done; true
