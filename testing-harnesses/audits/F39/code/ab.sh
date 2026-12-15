#!/bin/bash
# interleaved A B A B A per FROZEN.md; usage: ab.sh BASESTORE CANDSTORE CLASSES
b=$1; c=$2; cls=$3
for r in 1 2; do
  bin/read.sh /home/user/f39/bin/lab4.test $b ab-A$r $cls
  bin/read.sh /home/user/f39/bin/cand2.test $c ab-B$r $cls
done
bin/read.sh /home/user/f39/bin/lab4.test $b ab-A3 $cls
