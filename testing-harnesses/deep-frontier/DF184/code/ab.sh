#!/bin/bash
# usage: ab.sh PIN_TEST NEW_TEST STORE WORK ROUNDS ; arms in rotated order, each on a fresh copy of STORE
for r in $(seq $5); do for a in $(python3 -c "import sys;l=['pin','pinA','new'];r=int(sys.argv[1])%3;print(*l[r:]+l[:r])" $r); do
rm -rf $4; cp -r $3 $4; sync; t=$1; [ $a = new ] && t=$2; LAB184=$4 ARM=$a $t -test.run 'TestLab184Put$' | grep '^{'; done; done
