import collections, csv, sys
lanes = collections.defaultdict(dict)
for row in csv.reader(open(sys.argv[1])):
    if not row or row[0]!='ORACLE': continue
    _,family,workers,window,mode,n,lower,cost=row
    modes=lanes[family,int(workers),int(window)]
    m=int(mode)
    assert m not in modes
    modes[m]=int(lower),int(cost)
print('family\tworkers\twindows\tfifo_cpu_model_ns\tbins_pct\tsort_pct\tlocal_pct\tmeasured_cost_oracle_pct\tlower_bound_pct')
for family,workers in dict.fromkeys((f,w) for f,w,_ in lanes):
    cells=[x for (f,w,_),x in lanes.items() if (family,workers)==(f,w)]
    assert all(sorted(c)==list(range(5)) and len({r[0] for r in c.values()})==1 for c in cells)
    fifo=sum(c[0][1] for c in cells)
    totals=[sum(c[m][1] for c in cells) for m in range(1,5)]
    totals.append(sum(c[0][0] for c in cells))
    print(family,workers,len(cells),fifo,*[f'{100*(v/fifo-1):+.2f}' for v in totals],sep='\t')
