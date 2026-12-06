from pathlib import Path
from collections import defaultdict
from statistics import median
import re,sys
root=Path(sys.argv[1]); rows=defaultdict(list)
for path in sorted(root.glob('*.log')):
 mode=path.name.split('.')[0]
 for line in path.read_text().splitlines():
  m=re.match(r'(Benchmark\S+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op',line)
  if m:
   name=m[1].removeprefix('Benchmark').removesuffix('-1')
   rows[(mode,name)].append((float(m[2]),int(m[3]),int(m[4])))
print('mode\tbenchmark\tsamples\tmedian_ms\tmin_ms\tmax_ms\tmedian_B\tmedian_allocs')
for (mode,name),rs in sorted(rows.items()):
 ts=[r[0]/1e6 for r in rs]
 print(mode,name,len(rs),f'{median(ts):.6f}',f'{min(ts):.6f}',f'{max(ts):.6f}',median(r[1] for r in rs),median(r[2] for r in rs),sep='\t')
