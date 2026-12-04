#!/usr/bin/env python3
import csv,pathlib,re,statistics
p=pathlib.Path('raw')
def read(v):
 data={}
 for l in v.read_text().splitlines():
  m=re.match(r'^(Benchmark\S+)\s+\d+\s+([\d.]+) ns/op\s+(.*)',l)
  if not m:continue
  k=re.sub(r'-\d+$','',m[1])
  x={k:float(v) for v,k in re.findall(r'([\d.]+)\s+([\w/.-]+)',m[3])}
  data.setdefault(k,[]).append((float(m[2]),x.get('B/op',0),x.get('allocs/op',0),x.get('occurrences',0),x.get('hits',0)))
 return {k:(len(xs),*(statistics.median(x) for x in zip(*xs))) for k,xs in data.items()}

if (p/'inventory.log').exists():
 d=read(p/'inventory.log')
 with (p/'inventory.tsv').open('w') as w:
  out=csv.writer(w,delimiter='\t',lineterminator='\n')
  out.writerow(('case','samples','ns','B','allocs','occurrences','hits','ns_delta_pct','B_delta_pct'))
  for k,t in sorted(d.items()):
   ref=d.get(k.rsplit('/',1)[0]+'/stock')
   out.writerow((k,*t,*[round(100*(t[i]/ref[i]-1),3) if ref and ref[i] else 'NA' for i in (1,2)]))
files=sorted(p.glob('full-*-*.log'))
if files:
 d={}
 for f in files:
  _,i,arm=f.stem.split('-')
  for k,val in read(f).items():
   d.setdefault(k,{}).setdefault(i,{})[arm]=val
 with (p/'full-paired.tsv').open('w') as w:
  out=csv.writer(w,delimiter='\t',lineterminator='\n')
  out.writerow(('case','pairs','ns_delta_pct','B_delta_pct','alloc_delta_pct','faster','base_ns','new_ns','base_B','new_B'))
  for k,rep in sorted(d.items()):
   ok=[(x['baseline'],x['candidate']) for x in rep.values() if {'baseline','candidate'}<=x.keys()]
   if not ok:continue
   st=lambda j,x:round(statistics.median(t[x][j] for t in ok),3)
   out.writerow((k,len(ok),*[round(statistics.median(100*(y[j]/x[j]-1) for x,y in ok),3) for j in (1,2,3)],sum(y[1]<x[1] for x,y in ok),st(1,0),st(1,1),st(2,0),st(2,1)))
