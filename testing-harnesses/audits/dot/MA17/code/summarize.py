import collections, pathlib, re, statistics, sys
pat=re.compile(r'^BenchmarkMA17/(\S+)-4\s+\d+\s+([0-9.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op',re.M)
print('lane\tsamples\tbase_ns\tvariant_ns\tpaired_pct\twins\tbase_bytes\tvariant_bytes\tbase_allocs\tvariant_allocs')
rows=collections.defaultdict(list)
for file in sys.argv[1:]:
 p=pathlib.Path(file)
 a={f:(float(t),int(b),int(k)) for f,t,b,k in pat.findall(p.read_text())}
 q=p.with_name(p.name.removesuffix('.base')+'.candidate')
 b={f:(float(t),int(b),int(k)) for f,t,b,k in pat.findall(q.read_text())}
 assert a and a.keys()==b.keys(),(p,q)
 for f in a: rows[f].append((a[f],b[f]))
for f,r in rows.items():
 med=lambda arm,i:statistics.median(pair[arm][i] for pair in r)
 delta=statistics.median((p[1][0]/p[0][0]-1)*100 for p in r)
 print(f,len(r),med(0,0),med(1,0),f'{delta:+.2f}',sum(x[1][0]<x[0][0] for x in r),med(0,1),med(1,1),med(0,2),med(1,2),sep='\t')
