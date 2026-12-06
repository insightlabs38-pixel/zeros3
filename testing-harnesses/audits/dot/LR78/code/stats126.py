import collections, pathlib, sys, statistics
p=pathlib.Path(sys.argv[1]);d=collections.defaultdict(dict)
for f in p.glob('bench-*.log'):
 _,lane,i=f.stem.split('-')
 for line in f.read_text().splitlines():
  if not line.startswith("BenchmarkPD126/") or len(line.split())<10:continue
  x=line.split();name=x[0].split('/');n=name[2].split('-')[0]
  d[lane,name[1],int(n)][i]=(float(x[2]),int(x[-4]),int(x[-2]))
med=statistics.median
print('lane\tpath\tbytes\tn\tmedian_ns\tB/op\tallocs/op\tpaired_ratio')
for (l,path,n),rows in sorted(d.items()):
 base=d[l if l=='base' else 'base',path,n]
 paired=[rows[k][0]/base[k][0] for k in rows if k in base]
 if not paired:continue
 v=list(rows.values())
 print(l,path,n,len(v),*(round(med(a[i] for a in v),3) for i in range(3)),round(med(paired),4),sep='\t')
