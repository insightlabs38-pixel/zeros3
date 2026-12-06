import collections,pathlib,statistics as st,sys
d=collections.defaultdict(dict)
for f in pathlib.Path(sys.argv[1]).glob('bench-*.log'):
 _,lane,rep=f.stem.split('-')
 for l in f.read_text().splitlines():
  x=l.split()
  if len(x)<8 or not x[0].startswith('BenchmarkMA127/'):continue
  name=x[0].removeprefix('BenchmarkMA127/').split('-')[0]
  d[lane,name][rep]=float(x[2]),int(x[-4]),int(x[-2])
print('lane\tfixture\tn\tmedian_ns\tB/op\tallocs/op\tpaired_time_ratio')
for (l,n),r in sorted(d.items()):
 b=d.get(('base',n),{})
 ratios=[r[k][0]/b[k][0] for k in r if k in b]
 if not ratios:continue
 print(l,n,len(r),*(round(st.median(v[i] for v in r.values()),3) for i in range(3)),round(st.median(ratios),4),sep='\t')
