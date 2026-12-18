from pathlib import Path
from statistics import median
from collections import defaultdict
import re,sys
def run(path,base,arms):
 d=defaultdict(dict);count=defaultdict(int)
 for line in Path(path).read_text().splitlines():
  row=re.fullmatch(r'round=(\d+) arm=(\w+(?:-\w+)?)',line)
  if row:
   r,a=row.groups(); r=int(r)
   if a==base:
    count[r]+=1;a='before' if count[r]==1 else 'after'
  m=re.search(r'Benchmark[^ /]+/(copy|resume)-\d+\s+\d+\s+(\d+) ns/op(?:\s+(\d+) CPU-ns/op)?\s+(\d+) B/op\s+(\d+) allocs/op',line)
  if m:
   c,*data=m.groups(); d[c][r,a]=tuple(int(v) if v else None for v in data)
 def columns(data):return list(zip(*data))
 def med(data):return [median(v) if v[0] is not None else '-' for v in columns(data)]
 for c,data in d.items():
  rs=[r for r in range(1,7) if all((r,a) in data for a in ['before','after',*arms])]
  if not rs:continue
  print(c,len(rs),'rounds, ns/CPU-ns/B/allocs')
  print(base,med([data[r,a] for r in rs for a in ('before','after')]))
  for a in arms:
   vals=[data[r,a] for r in rs]; w=[]
   for i in range(2):
    w.append('-' if vals[0][i] is None else sum(data[r,a][i]<min(data[r,'before'][i],data[r,'after'][i]) for r in rs))
   print(a,med(vals),'strict wins',w)
p=Path(sys.argv[1]); run(p/'tiny.measure.log','control',['tiny'])
if (p/'mixed.measure.log').is_file():run(p/'mixed.measure.log','base-control',['control','tiny'])
