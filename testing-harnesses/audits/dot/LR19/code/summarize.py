#!/usr/bin/env python3
from pathlib import Path
from collections import defaultdict
from statistics import median
import math,re
raw=Path('raw')
line=re.compile(r'^(Benchmark[^\s]+?)(?:-\d+)?\s+\d+\s+([\d.]+)\s+ns/op.*?\s+([\d.]+)\s+B/op\s+([\d.]+)\s+allocs/op')
groups=defaultdict(dict)
for p in sorted(raw.glob('layout-[1-5].log')):
 for row in p.read_text().splitlines():
  m=line.match(row)
  if m:
   k,t,b,a=m.groups();_,shape,mode,kind=k.split('/')
   groups[('lab',shape,kind,mode)][p.stem[-1]]=(float(t),float(b),float(a))
for p in sorted(raw.glob('native-*-[1-5].log')):
 mode,num=p.stem.split('-')[1:]
 for row in p.read_text().splitlines():
  m=line.match(row)
  if m:
   k,t,b,a=m.groups();_,shape,kind=k.split('/')
   groups[('native',shape,kind,mode)][num]=(float(t),float(b),float(a))
for p in sorted(raw.glob('bridge-*-*.log')):
 m=re.fullmatch(r'bridge-(map|view)-([1-5])\.log',p.name)
 if not m:continue
 mode,num=m.groups()
 for row in p.read_text().splitlines():
  hit=line.match(row)
  if hit:
   k,t,b,a=hit.groups();_,shape,kind=k.split('/')
   groups[('bridge',shape,kind,mode)][num]=(float(t),float(b),float(a))
print('family\tshape\twork\tmode\tn\tbase_ns\tmode_ns\tpaired_pct\twin_pairs\tbase_bytes\tmode_bytes\tbase_allocs\tmode_allocs')
for (fam,shape,work,mode),q in sorted(groups.items()):
 baseline='map' if fam in ('lab','bridge') else 'stock'
 if mode==baseline:continue
 a=groups[(fam,shape,work,baseline)]
 common=q.keys()&a.keys()
 if not common: continue
 vals=lambda d,i: median(d[n][i] for n in common)
 print(fam,shape,work,mode,len(common),vals(a,0),vals(q,0),round(100*(median(q[n][0]/a[n][0] for n in common)-1),2),sum(q[n][0]<a[n][0] for n in common),vals(a,1),vals(q,1),vals(a,2),vals(q,2),sep='\t')

g=defaultdict(dict)
for row in (raw/'exact-and-retained.log').read_text().splitlines():
 if 'LR19HEAP ' not in row:continue
 _,content=row.split('LR19HEAP ',1)
 name,mode,roots,b,objects,wire=content.split()
 g[name][mode]=tuple(map(int,(roots,b,objects,wire)))
with (raw/'retained.tsv').open('w') as f:
 print('shape\tmethod\tindependent_roots\tbytes_per_root\tobjects_per_root\twire_bytes\tdelta_pct',file=f)
 for shape,modes in g.items():
  for mode,(n,b,o,w) in modes.items():print(shape,mode,n,b,o,w,round(100*(b/modes['map'][1]-1),2),sep='\t',file=f)
with (raw/'offset-bounds.tsv').open('w') as f:
 print('shape\tdescriptors\twire_B\texact_offsets_B\tabs_saving_ceiling_pct_wire\tEF_core_bits_per_offset_est\tEF_core_saving_pct_wire_est',file=f)
 for shape,n in [('narrow',12),('medium',512),('wide',5000),('mixed-holdout',18000),('longrefs-holdout',244)]:
  _,_,_,w=g[shape]['map']
  l=int(math.log2(w/n));core=n*l+n+(w>>l)+1
  print(shape,n,w,4*n,round(400*n/w,2),round(core/n,2),round(100*(4*n-math.ceil(core/8))/w,2),sep='\t',file=f)

with (raw/'native-retained.tsv').open('w') as f:
 print('method\trepeats\tloaded_roots_per_repeat\tmedian_retained_bytes\tmedian_retained_objects',file=f)
 for mode in ('map','view'):
  v=[]
  for p in raw.glob(f'bridge-live-{mode}-*.log'):
   for l in p.read_text().splitlines():
    if 'LR19LIVENATIVE ' in l:
     u=l.split('LR19LIVENATIVE ',1)[1].split()
     v.append(tuple(map(int,u[1:])))
  if v:
   print(mode,len(v),*(median(x[i] for x in v) for i in range(3)),sep='\t',file=f)
