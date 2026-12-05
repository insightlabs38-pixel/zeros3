from collections import defaultdict
from pathlib import Path
import csv,re,statistics,sys
root=Path(sys.argv[1])
xs=defaultdict(dict)
for p in sorted(root.glob('pair-*.txt')):
 m=re.fullmatch(r'pair-([a-z]+)-([a-z]+)-(\d+)-([a-z]+).txt',p.name)
 if not m: continue
 l,r,i,k=m.groups()
 for line in p.read_text().splitlines():
  f=line.split()
  if len(f)<4 or not f[0].startswith('BenchmarkMA67') or not f[1].isdigit(): continue
  assert len(f)%2==0
  for v,unit in zip(f[2::2],f[3::2]):
   xs[l,r,f[0],unit][int(i),k]=float(v)
w=csv.writer(sys.stdout)
w.writerow(['left','right','benchmark','unit','n','left_median','right_median','pair_ratio_median','pair_ratio_min','pair_ratio_max'])
for (l,r,b,u), vals in sorted(xs.items()):
 ids=sorted({i for i,k in vals if (i,l) in vals and (i,r) in vals})
 if not ids: continue
 a=[vals[i,l] for i in ids]
 z=[vals[i,r] for i in ids]
 ratios=[y/x for x,y in zip(a,z) if x]
 w.writerow([l,r,b,u,len(ids),statistics.median(a),statistics.median(z),*([statistics.median(ratios),min(ratios),max(ratios)] if ratios else ['', '', ''])])
