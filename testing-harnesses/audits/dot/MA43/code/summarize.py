import collections,csv,re,statistics,sys
from pathlib import Path
raw=Path(sys.argv[1]); phase=sys.argv[2]
samples=collections.defaultdict(dict)
for p in sorted((raw/phase).glob('*.log')):
 t=p.read_text()
 if not re.search(r'^PASS$',t,re.M):raise ValueError(p)
 if phase=='warm':i,l=p.stem.split('.'); names=('combined','rolling') if l=='stock' else (l,)
 else:v,i,l=p.stem.split('.');names=(v,)
 for L in t.splitlines():
  if not L.startswith('Benchmark'):continue
  label,n,*m=L.split()
  for v in names:samples[v,label][int(i),l]=dict(zip(m[1::2],m[::2]))
assert samples
w=csv.writer(sys.stdout); w.writerow(['variant','case','unit','stock_repeats','candidate_repeats','median_paired_ratio'])
for (v,name),m in sorted(samples.items()):
 for unit in m[1,'stock']:
  x,y=[[float(m[i,l][unit]) for i in (1,2,3)] for l in ('stock',v)]
  w.writerow([v,name,unit,';'.join('%g'%i for i in x),';'.join('%g'%i for i in y),statistics.median(b/a for a,b in zip(x,y)) if min(x)>0 else ''])
