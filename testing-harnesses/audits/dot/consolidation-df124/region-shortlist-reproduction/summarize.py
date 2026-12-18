from pathlib import Path
from collections import defaultdict
from statistics import median
import re,sys
for file in sys.argv[1:]:
 data=defaultdict(dict);count=defaultdict(int)
 for line in Path(file).read_text().splitlines():
  row=re.fullmatch(r"round=(\d+) arm=(\w+)",line)
  if row:
   r,a=row.groups();r=int(r)
   if a=="stock":
    count[r]+=1;a="before" if count[r]==1 else "after"
  found=re.search(r"Benchmark[^/ ]+/(\w+(?:-\w+)*)-\d+\s+\d+\s+(\d+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",line)
  if found:
   case,*vals=found.groups();data[case][r,a]=tuple(map(int,vals))
 print(Path(file).name)
 for case,table in data.items():
  rounds=[r for r in range(1,7) if all((r,a) in table for a in ('before','after','exactcap','heap'))]
  if not rounds:continue
  baseline=[table[r,a] for r in rounds for a in ('before','after')]
  col=lambda a: tuple(round(median(v),1) for v in zip(*a))
  print(case,'stock',col(baseline))
  for candidate in ('exactcap','heap'):
   v=[table[r,candidate] for r in rounds]
   better=sum(table[r,candidate][0]<min(table[r,'before'][0],table[r,'after'][0]) for r in rounds)
   ratio=median(2*table[r,candidate][0]/(table[r,'before'][0]+table[r,'after'][0]) for r in rounds)
   print(' ',candidate,col(v),'flanks',better,'/',len(v),'ratio',round(ratio,3))
