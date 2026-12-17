#!/bin/sh
# usage: faults.sh <store> <rounds>   (interleaves base and candidate per fault)
st=$1; rounds=${2:-2}
for f in none reset:/v1/info:1 reset:/v1/info:9 reset:/v2/chunks/upload:1 lost:/v2/chunks/upload:1 busy:/v2/chunks/upload:2 cut:/v2/negotiate:1 cut:/v2/negotiate:5 lost:/v1/commit:1 reset:/v1/commit:1 busy:/v1/commit:1 idle:2; do
 for v in base cand; do
  DF124_BIN=/tmp/z124/$v/zeros3 DF124_STORE=$st DF124_ROUNDS=$rounds DF124_FAULT=$f DF124_SYNC_FILE=/home/user/w124/fx.bin DF124_SYNC_FRESH_MB=24 \
   timeout 600 /tmp/z124/lab.test -test.run '^TestDF124Sync$' -test.v -test.timeout 20m 2>&1 | grep -E 'RESULT|FAIL|panic' | sed "s/.*RESULT /bin=$v /"
 done
done
