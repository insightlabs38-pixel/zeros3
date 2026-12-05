#!/bin/sh
# waits for batch A, then exactness checks for A, batch B, exactness checks for B
F=/home/user/f20; O=$F/raw/lanes
until grep -q '^static-ret ' $F/raw/batch_a.log 2>/dev/null; do sleep 15; done
$F/code/verify_lanes.sh $O $F/corpus/trace-dev.tsv static off cur sem sem-m1 sem-m1-nc cur-ret sem-ret static-ret > $F/raw/verify_a.log 2>&1
$F/code/batch_b.sh $O > $F/raw/batch_b.log 2>&1
$F/code/verify_lanes.sh $O $F/corpus/trace-dev.tsv static-noF static-noD static-noE static-noP static-noL static-noS static-noR static-noN static-b8 static-b8-ret off-cur > $F/raw/verify_b.log 2>&1
$F/code/verify_lanes.sh $O $F/corpus/trace-dev-noprune.tsv static-noprune >> $F/raw/verify_b.log 2>&1
echo done
