#!/bin/bash
# Held-out scored runs per FROZEN.md, started after the dev A/B finishes (30 runs).
source /home/user/f38/env.sh
while [ "$(wc -l < /home/user/f38/runs/ab/done.log)" -lt 30 ]; do sleep 20; done
H=/home/user/f38/runs/held; mkdir -p $H/novel
/home/user/f38/bin/run.sh $H default sogsks h-sq-auth h-sq-gen h-sst h-pq-polars h-rand
/home/user/f38/bin/run.sh $H strong sogsks h-sq-auth h-sq-gen h-sst h-pq-polars h-rand
cd /home/user/f38/data
for f in h-sq-auth h-sq-gen h-sst h-pq-polars h-rand; do
  F38_MANIFEST=/home/user/f38/data/$f.tsv F38_DUMP=$H/novel/$f.bin /home/user/f38/bin/f38probe.pin.test -test.run '^TestF38Probe$' -test.v -test.timeout 1h > $H/novel/$f.probe.txt 2>&1
  F38_LONG=$H/novel/$f.bin /home/user/f38/bin/f38probe.pin.test -test.run '^TestF38Long$' -test.timeout 1h > $H/novel/$f.long.txt 2>&1
  b=$H/novel/$f.bin; echo -e "F38NOVEL\t$f\tnovel_raw=$(stat -c%s $b)\tsolid_gzip6=$(gzip -6 -c $b|wc -c)\tsolid_xz=$(xz -9e -T1 -c $b|wc -c)" >> $H/novel/summary.txt
  echo "$f probe/long done $(date -u +%H:%M:%S)" >> $H/done.log
done
/home/user/f38/venv/bin/python3 -I /home/user/f38/code/ext38.py /home/user/f38/data/h-sq-auth.tsv /home/user/f38/data/h-sq-gen.tsv /home/user/f38/data/h-sst.tsv /home/user/f38/data/h-pq-polars.tsv /home/user/f38/data/h-rand.tsv > $H/ext.txt 2>&1
echo "ext done $(date -u +%H:%M:%S)" >> $H/done.log
