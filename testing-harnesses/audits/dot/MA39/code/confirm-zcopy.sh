#!/usr/bin/env bash
# Run from the MA39 scratch root after the rest of the timed work, using already built test binaries.
set -euo pipefail
: "${MA39_FIXTURES:?point at fixture root}"
export GOMAXPROCS=3 LC_ALL=C
TIMEFORMAT="%U,%S,%R"
mkdir -p raw/confirm-zcopy
for i in 1 2 3 4 5; do
  if ((i%2)); then order=(stock zcopy); else order=(zcopy stock); fi
  for lane in "${order[@]}"; do
    p="raw/confirm-zcopy/$i-$lane"
    { time "tmp/$lane.test" -test.run '^$' -test.bench '^BenchmarkMA39Zstd$' -test.benchtime=4x -test.count=1 -test.cpu=3 -test.benchmem > "$p.log"; } 2> "$p.csv"
  done
done
python3 - <<'PY'
from pathlib import Path
import statistics
p=Path('raw/confirm-zcopy')
def read(i,lane):
    u,s,e=map(float,(p/f'{i}-{lane}.csv').read_text().strip().split(','))
    return u+s,e
c=[(i,*read(i,'stock'),*read(i,'zcopy')) for i in range(1,6)]
with (p/'summary.csv').open('w') as f:
    f.write('rep,base_cpu_s,base_wall_s,alt_cpu_s,alt_wall_s,paired_cpu_pct\n')
    for i,bc,bw,ac,aw in c:
        f.write(f'{i},{bc:.3f},{bw:.3f},{ac:.3f},{aw:.3f},{100*(ac/bc-1):.2f}\n')
    print('median paired CPU %',statistics.median(100*(ac/bc-1) for _,bc,_,ac,_ in c))
PY
