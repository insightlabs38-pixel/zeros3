#!/usr/bin/env bash
# Run after the paired matrices using the existing core binaries in tmp.
set -euo pipefail
: "${LR28_FIXTURES:?point at the verified fixture root}"
export GOMAXPROCS=3 LC_ALL=C
export LR28_MODEL_ONLY=1
unset LR28_FAMILY
TIMEFORMAT='%U,%S,%R'
out=raw/fixed-core; mkdir -p "$out"
for rep in 1 2 3 4 5; do
 case "$rep" in
 1) order=(stock reader prefix both);;
 2) order=(both prefix reader stock);;
 3) order=(reader stock both prefix);;
 4) order=(prefix both stock reader);;
 5) order=(stock prefix reader both);;
 esac
 for lane in "${order[@]}"; do
  p="$out/$rep-$lane"
  { time "./tmp/$lane.test" -test.run '^$' -test.bench '^BenchmarkLR28Native$/^(lua|nginx|zstd-src-fragment)$/^explicit-false$' -test.benchtime=4x -test.cpu=3 -test.count=1 -test.benchmem > "$p.log"; } 2> "$p.time"
  grep -qx PASS "$p.log"
 done
done
python3 - <<'PY'
from pathlib import Path
import csv,statistics
p=Path('raw/fixed-core')
def get(i,v):
    a,b,c=map(float,(p/f'{i}-{v}.time').read_text().split(','));return a+b,c
with (p/'summary.csv').open('w') as f:
    w=csv.writer(f,lineterminator='\n');w.writerow(('variant','rep','stock_cpu_s','alt_cpu_s','paired_cpu_pct','stock_wall_s','alt_wall_s'))
    for v in ('reader','prefix','both'):
        changes=[]
        for i in range(1,6):
            s,sw=get(i,'stock');a,aw=get(i,v)
            change=100*(a/s-1);changes.append(change)
            w.writerow((v,i,round(s,3),round(a,3),round(change,2),sw,aw))
        print(v, 'median paired CPU %',statistics.median(changes), 'range',min(changes),max(changes))
PY
