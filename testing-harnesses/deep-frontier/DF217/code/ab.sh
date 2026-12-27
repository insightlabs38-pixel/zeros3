cd /home/user/lab/bench
: > ab.jsonl
for round in 1 2; do for set in H1 H2; do for m in "array /tmp/zeros3" "objects /tmp/zeros3-pin"; do set -- $m
  /home/user/lab/venv/bin/python held.py $1 $2 $set 2>&1 | grep '^{' | sed "s/^{/{\"round\": $round, /" >> ab.jsonl
done; done; done
echo done >> ab.log
