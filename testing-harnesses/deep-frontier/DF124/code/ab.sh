#!/bin/sh
# usage: ab.sh <store> <dir> <pairs> <A> <B>   interleaved no-fault directory sync, ABAB / BABA alternating
st=$1; dir=$2; n=$3; A=$4; B=$5
i=0
while [ $i -lt $n ]; do
 if [ $((i%2)) -eq 0 ]; then order="$A $B"; else order="$B $A"; fi
 for v in $order; do
  rm -rf /home/user/w124/tmpst; cp -a $st /home/user/w124/tmpst; cp $st.oracle.json /home/user/w124/tmpst.oracle.json; sync
  DF124_BIN=/tmp/z124/$v/zeros3 DF124_STORE=/home/user/w124/tmpst DF124_ROUNDS=1 DF124_FAULT=none DF124_SYNC_DIR=$dir \
   timeout 900 /tmp/z124/lab.test -test.run '^TestDF124SyncDir$' -test.v -test.timeout 30m 2>&1 | grep -E 'RESULT|FAIL|panic' | sed "s/.*RESULT /bin=$v pair=$i /"
 done
 i=$((i+1))
done
