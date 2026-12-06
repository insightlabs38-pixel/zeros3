import collections, pathlib, sys, statistics
p=pathlib.Path(sys.argv[1])
med=statistics.median
samples=collections.defaultdict(dict)
for f in p.glob('bench-*.txt'):
    _,lane,i,mode=f.stem.split('-')
    for l in f.read_text().splitlines():
        if not l.startswith('BenchmarkMA125/'):continue
        x=l.split()
        samples[lane,x[0].split('/')[1].split('-')[0],mode][i]=(float(x[2]),int(x[-4]),int(x[-2]))
print('lane\tprofile\tmode\tn\tns\tB/op\tallocs/op\tpaired_ns_ratio')
for (l,p,m),v in sorted(samples.items()):
    base=samples[l,p,'off']
    s=list(v.values())
    print(l,p,m,len(s),*(round(med(x[i] for x in s),3) for i in range(3)),round(med(v[k][0]/base[k][0] for k in v if k in base),4),sep='\t')
