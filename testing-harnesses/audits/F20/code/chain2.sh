#!/bin/sh
F=/home/user/f20; O=$F/raw/lanes
until grep -q '^done' $F/raw/chain1.log 2>/dev/null; do sleep 15; done
$F/code/build_v3.sh > $F/raw/build_v3.log 2>&1 || { echo build_v3 failed; exit 1; }
$F/code/batch_c.sh $O > $F/raw/batch_c.log 2>&1 || echo batch_c failed
sed -i 's#\$F/bin2/#$F/bin3/#g' $F/code/verify_lanes.sh
$F/code/verify_lanes.sh $O $F/corpus/trace-dev.tsv static3 sem3 sem3-ret sem3-m1 sem3-m1-ret cur-repro cur-repro-ret > $F/raw/verify_c.log 2>&1
$F/code/retro_build.sh > $F/raw/retro_build.log 2>&1 || { echo retro_build failed; exit 1; }
$F/code/retro_snapshot.sh > $F/raw/retro_snapshot.log 2>&1 || { echo retro_snapshot failed; exit 1; }
python3 -I $F/code/retro_run.py $F/run/retro-snap $F/raw/retro > $F/raw/retro_run.log 2>&1 || echo retro_run failed
echo done
