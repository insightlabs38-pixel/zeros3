from pathlib import Path
from collections import defaultdict
from statistics import median
import sys,re
r=defaultdict(list)
for f in sorted(Path(sys.argv[1]).glob('*.cpu')):
  a=re.match(r'(go-amd64|go-arm64|all|stock)-(\d+)-(steady|pressure|churn|cold)-(.+)-(\d+)\.cpu$',f.name)
  assert a is not None,f
  g,q,p,m,n=a.groups()
  vals=list(map(float,f.read_text().split()))
  assert len(vals) in (3,4),f
  r[g,q,p,m].append((vals[0]+vals[1],vals[2],(vals[3] if len(vals)==4 else 0)))
print('group\tquota_MiB\tphase\tpolicy\truns\tcpu_s\twall_s\tmax_rss_KiB\tcpu_vs_stock')
for k,v in sorted(r.items()):
 m=lambda col:median([x[col] for x in v])
 base=median([x[0] for x in r[k[:-1]+('stock',)]])
 print('\t'.join([*k,str(len(v)),f'{m(0):.3f}',f'{m(1):.3f}',f'{m(2):.0f}' if m(2)>0 else 'NA',f'{m(0)/base:.4f}']))
