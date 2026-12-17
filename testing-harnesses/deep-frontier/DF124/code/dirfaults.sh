#!/bin/sh
# usage: dirfaults.sh <store> <dir> <rounds> <faults...>   (interleaves base and candidate per fault)
st=$1; dir=$2; rounds=$3; shift 3
for f in "$@"; do
 for v in base cand; do
  rm -rf /home/user/w124/tmpst; cp -a $st /home/user/w124/tmpst; cp $st.oracle.json /home/user/w124/tmpst.oracle.json
  DF124_BIN=/tmp/z124/$v/zeros3 DF124_STORE=/home/user/w124/tmpst DF124_ROUNDS=$rounds DF124_FAULT=$f DF124_SYNC_DIR=$dir \
   timeout 900 /tmp/z124/lab.test -test.run '^TestDF124SyncDir$' -test.v -test.timeout 30m 2>&1 | grep -E 'RESULT|FAIL|panic' | sed "s/.*RESULT /bin=$v /"
 done
done
