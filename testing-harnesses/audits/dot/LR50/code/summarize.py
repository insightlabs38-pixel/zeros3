#!/usr/bin/env python3
import glob,re,statistics as stat,sys
from pathlib import Path
root=Path(sys.argv[1] if len(sys.argv)>1 else 'raw')
rows={}
for p in root.glob('bench-*-*.txt'):
 m=re.fullmatch(r'bench-(\d+)-(stock|hash|xor|selected|bounded)\.txt',p.name)
 if not m: continue
 rep,v=m.groups()
 for ln in p.read_text().splitlines():
  t=ln.split()
  if not t or not t[0].startswith("BenchmarkLR50/"): continue
  if len(t)<8: continue
  vals={t[i+1]:float(t[i]) for i in range(2,len(t)-1,2)}
  rows.setdefault(t[0].split('/',1)[1],{}).setdefault(v,{})[rep]=vals
print("case\tvariant\tn\tmedian_ms\tpaired_median_ratio\tpack_bytes\tpack_calls\talloc_bytes\tallocs")
for name, vs in sorted(rows.items()):
 for v in ['stock','hash','xor','selected','bounded']:
  if v not in vs or 'stock' not in vs:continue
  data=vs[v]
  reps=sorted(data.keys()&vs['stock'].keys())
  if not reps:continue
  med=lambda key:stat.median([data[r].get(key,0) for r in reps])
  print(f"{name}\t{v}\t{len(reps)}\t{med('ns/op')/1e6:.3f}\t{stat.median(data[r]['ns/op']/vs['stock'][r]['ns/op'] for r in reps):.3f}\t{med('pack-B/op'):.0f}\t{med('pack-calls/op'):.0f}\t{med('B/op'):.0f}\t{med('allocs/op'):.0f}")
