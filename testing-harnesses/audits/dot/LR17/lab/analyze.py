#!/usr/bin/env python3
import csv,pathlib,re,statistics
p=pathlib.Path('raw')
def read(path):
 d={}
 for l in path.read_text().splitlines():
  m=re.match(r'^(Benchmark\S+)\s+\d+\s+([\d.]+) ns/op\s+(.*)',l)
  if not m:continue
  key=re.sub(r'-\d+$','',m[1])
  a={k:float(v) for v,k in re.findall(r'([\d.]+)\s+([\w/.-]+)',m[3])}
  d.setdefault(key,[]).append((float(m[2]),a.get('B/op',0),a.get('allocs/op',0),a.get('unique',0),a.get('scratch-B',0)))
 return {k:(len(x),tuple(statistics.median(col) for col in zip(*x))) for k,x in d.items()}
for kind in ('order','core','guard','spill','native'):
 files=sorted(p.glob(f'{kind}*.log'))
 if not files:continue
 with (p/f'{kind}.tsv').open('w') as fh:
  w=csv.writer(fh,delimiter='\t',lineterminator='\n')
  w.writerow(('run','case','n','ns','B','allocs','unique','scratch_B','pct_ns_vs_stock','pct_B_vs_stock'))
  arms={f.stem:read(f) for f in files}
  for run,d in arms.items():
   for k,(n,x) in sorted(d.items()):
    key=k.rsplit('/',1)[0]+'/stock'
    if '-' in run:
     ref=arms.get(run.rsplit('-',1)[0]+'-stock',{}).get(k)
    else:
     ref=d.get(key)
    delta=['NA','NA'] if not ref else [round(100*(x[i]/ref[1][i]-1),3) if ref[1][i] else 'NA' for i in (0,1)]
    w.writerow([run,k,n,*x,*delta])
