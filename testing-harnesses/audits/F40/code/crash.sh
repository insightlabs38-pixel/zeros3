#!/bin/bash
# crash.sh SECONDS...: kill -9 a native-candidate lab run on h-requests after each delay, then deep-verify the
# store with the pin binary (old binary) and the candidate binary; finally a full run verified by the pin binary.
. /home/user/f40/code/families.sh; fam h-requests
B=/home/user/f40/lab; S=/home/user/f40/stores
run() { F40_CLASS=native F40_BUCKETS=24,168,720,4320,17520 F40_GUARD_KIB=1024 F40_KEEP=$KEEP F40_MANIFEST=$MAN F40_SCRIPT="$SCRIPT" \
  F40_RECOUT=/tmp/crash.rec.tsv F40_KEEPDIR=$1 $B/native.test -test.run '^TestF40Lab$' -test.v -test.timeout 1h; }
for d in "$@"; do
  rm -rf $S/crash; run $S/crash > /tmp/crash.log 2>&1 & p=$!; sleep $d; kill -9 $p; wait $p 2>/dev/null
  echo "kill after ${d}s: steps=$(grep -c ^F40STEP /tmp/crash.log)"
  echo " pin    verify -deep: $($B/zeros3-pin verify -deep -store $S/crash 2>&1 | tail -1)"
  echo " native verify -deep: $($B/zeros3-native verify -deep -store $S/crash 2>&1 | tail -1)"
done
rm -rf $S/crash; run $S/crash > /tmp/crash.log 2>&1; echo "full run: $(grep -E '^(--- |F40CHECK)' /tmp/crash.log | cut -c1-80 | tr '\n' ' ')"
echo " pin    verify -deep after full native run: $($B/zeros3-pin verify -deep -store $S/crash 2>&1 | tail -1)"
rm -rf $S/crash
