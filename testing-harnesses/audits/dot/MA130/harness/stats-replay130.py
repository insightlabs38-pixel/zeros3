from pathlib import Path
import collections,statistics as st,sys
d=collections.defaultdict(dict)
for f in Path(sys.argv[1]).glob('bench-*.log'):
 lane,rep=f.stem.removeprefix('bench-').rsplit('-',1)
 for l in f.read_text().splitlines():
  x=l.split()
  if len(x)<8 or not x[0].startswith('BenchmarkMA130ReplaySpan/'):continue
  d[lane,x[0].removeprefix('BenchmarkMA130ReplaySpan/')][rep]=float(x[2]),int(x[-4]),int(x[-2])
print('lane\tfixture\tn\tmedian_ns\tB/op\tallocs/op\tpaired_time_ratio')
for (l,n),r in sorted(d.items()):
 b=d.get(('base',n),{})
 z=[v[0]/b[k][0] for k,v in r.items() if k in b]
 if z:print(l,n,len(r),*(round(st.median(v[i] for v in r.values()),3) for i in range(3)),round(st.median(z),4),sep='\t')
