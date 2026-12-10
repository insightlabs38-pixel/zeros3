#!/bin/bash
source /home/user/f27/env.sh
cd /home/user/eng
RX='^(TestP1C|TestSeg|TestDF5[0-9]|TestDF6[0-6]|TestJournal|TestCopy|TestVersion|TestRestore|TestPrune|TestSnapshot|TestBundle|TestFB03|TestFB10|TestB4|TestP3_|TestCompact|TestRepack)'
for lane in default:X_F27=1 txn:ZEROS3_PUBLICATION=txn j2:ZEROS3_JOURNAL_FORMAT=j2 loose:ZEROS3_SMALL_OBJECT_STORAGE=off; do
  n=${lane%%:*}; e=${lane#*:}
  /home/user/f27/bin/t1run -mode normal -run "$RX" -env "$e" -cache /home/user/f27/lanes/cache -evidence /home/user/f27/lanes/$n.json -summary /home/user/f27/lanes/$n.tsv > /home/user/f27/lanes/$n.log 2>&1
  echo "$n rc=$?" >> /home/user/f27/lanes/done.txt
done
