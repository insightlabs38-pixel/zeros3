#!/bin/bash
# F35 C2 footprint: fresh empty txn store, S1 mix at RATE for DUR s (lab bodies), with and without ZEROS3_SEGMENT_MAX_KIB=4097;
# bytes at end, after repack -apply, after gc -apply + repack -apply; seal counts from /status are in the scored runs.
BIN=$1; OUT=$2; SEED=$3; RATE=${4:-100}; DUR=${5:-10}
K="-access-key AKIAZEROS3EXAMPLE01 -secret-key zeros3exampleSecretKeyForM1TestingOnly01"
for arm in B C2; do
  e=""; [ $arm = C2 ] && e="ZEROS3_SEGMENT_MAX_KIB=4097"
  st=/home/user/f35/scratch/footc2_$arm; rm -rf $st
  env -u AWS_ACCESS_KEY_ID -u AWS_SECRET_ACCESS_KEY $e $BIN serve -addr 127.0.0.1:19600 $K -store $st -maintenance off > $OUT.$arm.srv.log 2>&1 & sp=$!
  for i in $(seq 1 100); do curl -s -o /dev/null 127.0.0.1:19600/ && break; sleep 0.1; done
  L="/home/user/f35/bin/f35load -bucket f35 -endpoint http://127.0.0.1:19600"
  $L -mode fill -small 0 -large 0 -fam 0 -dead 0 > /dev/null 2>&1
  $L -rate $RATE -dur ${DUR}s -mix put_small:8,put_med:2 -seed $SEED -conc 32 -putlog $OUT.$arm.puts > /dev/null 2>&1
  kill -TERM $sp; while kill -0 $sp 2>/dev/null; do sleep 0.1; done
  pay=$(awk '$6=="true"{s+=$3}END{print s}' $OUT.$arm.puts)
  put=$(du -sb $st | cut -f1)
  env $e $BIN repack -store $st -apply > /dev/null 2>&1; rp=$(du -sb $st | cut -f1)
  env $e $BIN gc -store $st -apply > /dev/null 2>&1; env $e $BIN repack -store $st -apply > /dev/null 2>&1; gr=$(du -sb $st | cut -f1)
  v=$($BIN verify -deep -store $st 2>&1 | grep -i result | tr -s ' ')
  echo "$arm seed=$SEED payload=$pay put=$put repack=$rp gc+repack=$gr per_payload_end=$(echo "scale=4;$gr/$pay"|bc) verify=[$v] packs=$(ls $st/packs | wc -l)"
done
