#!/usr/bin/env python3
import csv,pathlib,re,statistics,sys
p=pathlib.Path(sys.argv[1] if len(sys.argv)>1 else 'raw')
def read(p):
 r={}
 for l in p.read_text().splitlines():
  m=re.match(r'^(Benchmark\S+)\s+\d+\s+([\d.]+) ns/op\s+(.*)',l)
  if not m:continue
  name=re.sub(r'-\d+$','',m[1])
  x={k:float(v) for v,k in re.findall(r'([\d.]+)\s+([\w/.-]+)',m[3])}
  r.setdefault(name,[]).append((float(m[2]),x.get('B/op',0),x.get('allocs/op',0),x.get('occurrences',0),x.get('unique',0)))
 return r
for stem in ['batch','variants','atomic','cursor','planner','deep','migration','holdout']:
 data={}
 with (p/(stem+'.tsv')).open('w') as o:
  w=csv.writer(o,delimiter='\t',lineterminator='\n')
  w.writerow(('run','case','n','ns','B','allocs','occurrences','unique'))
  for g in sorted(p.glob(stem+'*.log')):
   d=read(g);data[g.stem]=d
   for k,rows in sorted(d.items()):
    w.writerow([g.stem,k,len(rows),*(round(statistics.median(v),2) for v in zip(*rows))])
 if not any(x.endswith('-stock') for x in data):continue
 with (p/(stem+'-paired.tsv')).open('w') as o:
  w=csv.writer(o,delimiter='\t',lineterminator='\n');w.writerow(('case','candidate','pairs','ns_delta_pct','B_delta_pct','alloc_delta_pct','stock_ns','new_ns','stock_B','new_B'))
  options={}
  for fname,d in data.items():
   if fname.endswith('-stock'):continue
   run,arm=fname.rsplit('-',1)
   for k,rows in d.items():
    if k not in data.get(run+'-stock',{}):continue
    ns=tuple(map(statistics.median,zip(*rows))); bs=tuple(map(statistics.median,zip(*data[run+'-stock'][k])))
    options.setdefault((k,arm),[]).append((ns,bs))
  for (k,arm),rows in sorted(options.items()):
   ratios=[round(statistics.median(100*(t[i]/b[i]-1) if b[i] else 0 for t,b in rows),3) for i in range(3)]
   w.writerow([k,arm,len(rows),*ratios,*(round(statistics.median(r[j][i] for r in rows),2) for i in range(2) for j in [1,0])])
