#!/bin/bash
# F35 footprint check (FROZEN section 8, DF75 random-content regression): fresh empty store per mode,
# uniform-random PUT bodies, then offline repack -apply, gc -apply, repack -apply; du -sb and verify -deep after each.
# usage: foot.sh BIN OUT SEED [MIX] [RATE] [DUR]
BIN=$1; OUT=$2; SEED=$3; MIX=${4:-put_tiny:1}; RATE=${5:-200}; DUR=${6:-6}
K="-access-key AKIAZEROS3EXAMPLE01 -secret-key zeros3exampleSecretKeyForM1TestingOnly01"
for mode in split txn; do
  st=/home/user/f35/scratch/foot_$mode; rm -rf $st
  env -u AWS_ACCESS_KEY_ID -u AWS_SECRET_ACCESS_KEY ZEROS3_PUBLICATION=$mode $BIN serve -addr 127.0.0.1:19600 $K -store $st -maintenance off > $OUT.$mode.srv.log 2>&1 &
  sp=$!
  for i in $(seq 1 100); do curl -s -o /dev/null 127.0.0.1:19600/ && break; sleep 0.1; done
  L="/home/user/f35/bin/f35load -bucket f35 -endpoint http://127.0.0.1:19600"
  $L -mode fill -small 0 -large 0 -fam 0 -dead 0 > /dev/null 2>&1
  $L -rndbody -rate $RATE -dur ${DUR}s -mix $MIX -seed $SEED -conc 4 -putlog $OUT.$mode.puts > $OUT.$mode.load.json 2>/dev/null
  $L -rndbody -mode verify -putlog $OUT.$mode.puts > $OUT.$mode.oracle.json 2>/dev/null
  kill -TERM $sp; while kill -0 $sp 2>/dev/null; do sleep 0.1; done
  put=$(du -sb $st | cut -f1)
  ZEROS3_PUBLICATION=$mode $BIN repack -store $st -apply > /dev/null 2>&1; rp=$(du -sb $st | cut -f1)
  ZEROS3_PUBLICATION=$mode $BIN gc -store $st -apply > /dev/null 2>&1
  ZEROS3_PUBLICATION=$mode $BIN repack -store $st -apply > /dev/null 2>&1; gr=$(du -sb $st | cut -f1)
  v=$(ZEROS3_PUBLICATION=$mode $BIN verify -deep -store $st 2>&1 | grep -i "result" | head -1 | tr -s ' ')
  o=$(python3 -c "import json;print(json.load(open('$OUT.$mode.oracle.json'))['pass'])" 2>/dev/null)
  n=$(wc -l < $OUT.$mode.puts)
  echo "$mode seed=$SEED mix=$MIX puts=$n put=$put repack=$rp gc+repack=$gr verify=[$v] oracle=$o"
done
