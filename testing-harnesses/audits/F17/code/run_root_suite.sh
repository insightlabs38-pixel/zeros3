#!/bin/bash
# Root test suite of 89cf2f4 + both F17 engine patches (default off), built with the pinned go1.27.0 from the root
# module (standard library only). Top-level tests split round-robin into 2 shards, each one sequential process.
set -e
cd /home/user/wt/both
go test -c -o /home/user/f17/bin/both.test .
/home/user/f17/bin/both.test -test.list '.*' | grep -E '^(Test|Fuzz|Example)' > /home/user/f17/t1/tests.txt
for s in 0 1; do
  awk -v s=$s 'NR%2==s' /home/user/f17/t1/tests.txt | paste -sd'|' > /home/user/f17/t1/shard$s.re
  ( /home/user/f17/bin/both.test -test.run "^($(cat /home/user/f17/t1/shard$s.re))\$" -test.count=1 -test.timeout 120m -test.v > /home/user/f17/t1/shard$s.log 2>&1; echo "shard $s exit $?" >> /home/user/f17/t1/done.txt ) &
done
wait
