#!/bin/bash
# hold.sh: the held-out runs of HOLDOUT.md, pin and new side by side (S: scratch directory)
cd $(dirname $0); export LAB_RESTARTS=0 LIMIT=1500
pair() { ./run.sh pin $1 $2 1 99 24 h$3-pin-$1-$2 & ./run.sh new $1 $2 1 99 24 h$3-new-$1-$2 & wait; }
for n in word num; do pair holdw $n 1; done; pair holdl word 1; pair holdl num 1; for n in num word; do pair holdw $n 2; done; pair holdl hash 1
