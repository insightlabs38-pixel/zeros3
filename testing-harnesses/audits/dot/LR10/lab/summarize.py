import collections,csv,statistics,sys
for name in sys.argv[1:]:
    lanes=collections.defaultdict(dict)
    for line in csv.reader(open(name)):
        if not line:continue
        if line[0]=='LR10':
            _,family,pair,mode,n,wall,slices,of,peak=line
            key=(int(pair),int(mode))
            assert key not in lanes[family]
            lanes[family][key]=[int(wall)]
        elif line[0]=='SIGNED':
            _,pair,mode,n,*v=line
            key=(int(pair),int(mode))
            assert key not in lanes['signed']
            lanes['signed'][key]=list(map(int,v))
    print('family\tmode\tmetric\tpairs\tbase_ns\tarm_ns\tpaired_pct\twins')
    for f,r in lanes.items():
        pairs=sorted(set(i for i,_ in r))
        modes=sorted(set(m for _,m in r))
        assert len(r)==len(pairs)*len(modes)
        labels=['wall','put_p50','put_p95','get_p50','get_p95','peek_p50','peek_p95'] if f=='signed' else ['replay_wall']
        for m in modes[1:]:
            for i,label in enumerate(labels):
                base=[r[p,0][i] for p in pairs]; arm=[r[p,m][i] for p in pairs]
                assert min(base)>0 and min(arm)>0,(f,m,i)
                d=statistics.median(b/a-1 for a,b in zip(base,arm))*100
                print(f,m,label,len(pairs),statistics.median(base),statistics.median(arm),f'{d:+.2f}',sum(b<a for a,b in zip(base,arm)),sep='\t')
