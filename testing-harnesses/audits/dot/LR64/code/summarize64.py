"""Pair compiled and uncompiled exact native query measurements."""
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys
d=defaultdict(lambda:defaultdict(list))
for path in map(Path,sys.argv[1:]):
 for line in path.read_text().splitlines():
  r=line.split(': ',1)[-1].strip().split('\t')
  if r[0] not in ('prices64','warm64'):continue
  src,dst,span,kind=r[1:5]
  d[src,dst,int(span),kind][r[0]].append(tuple(map(int,r[5:])))
print('base\ttarget\tframe_goal\tmode\tn\tenvelope_B\tframe_count\tmax_span\tcold_base_bytes_p95\tcold_calls_p95\tenc_us\tcold_p95_ns\tcompiled_B\twarm_base_bytes_p95\twarm_calls_p95\twarm_p95_ns\twarm_min_ns\twarm_max_ns')
for key,vals in sorted(d.items()):
 a,b=vals['prices64'],vals['warm64']
 assert len(a)==len(b)
 assert len({r[:3] for r in a})==1
 assert len({r[:3] for r in b})==1
 cold=[int(median(z)) for z in zip(*a)]
 hot=[int(median(z)) for z in zip(*b)]
 print(*key,len(a),*cold[:5],*cold[6:8],*hot,min(r[-1] for r in b),max(r[-1] for r in b),sep='\t')
