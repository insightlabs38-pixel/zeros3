#!/bin/bash
# Bundle import into a new store, `snapshot restore` to a live bucket, then `serve -maintenance all` (2 s ticks) for 130 s.
# One JSON row per engine: allocated bytes after the restore and at the end, server CPU after the restore, deep verify.
: "${S:?scratch directory}"; W=$S/w/move
for b in "$@"; do rm -rf $W/d2; $S/bin/zeros3-$b bundle import -store $W/d2 -in $W/b.zs3b >/dev/null
 $S/bin/zeros3-$b serve -store $W/d2 -addr 127.0.0.1:19882 -access-key panel -secret-key panelpanel -maintenance all -maintenance-interval 2s > $W/s.log 2>&1 & p=$!
 sleep 1; $S/venv/v/bin/python3 $S/mkb.py; $S/bin/zeros3-$b snapshot restore -endpoint http://127.0.0.1:19882 -access-key panel -secret-key panelpanel $(cat $W/snap) s3://live > $W/r.log 2>&1 || echo FAIL restore
 a=$(du -s -B1 $W/d2 | cut -f1); t0=$(awk '{print ($14+$15)/100}' /proc/$p/stat); sleep 130
 c=$(awk -v t=$t0 '{print ($14+$15)/100-t}' /proc/$p/stat); kill $p; wait $p
 v=$($S/bin/zeros3-final verify -deep -store $W/d2 | tail -1 | awk '{print $2}')
 echo "{\"arm\":\"$b\",\"bundle\":$(stat -c %s $W/b.zs3b),\"restored\":$a,\"after_130s\":$(du -s -B1 $W/d2 | cut -f1),\"maint_cpu_s\":$c,\"verify\":\"$v\"}" >> $S/out/restore.jsonl
done; echo finished
