import collections,pathlib,statistics,sys
p=pathlib.Path(sys.argv[1]);rows=collections.defaultdict(dict)
for f in p.glob('panel-*.log'):
    ls=f.read_text().splitlines()
    if ls[-1:]!=['PASS']:continue
    _,lane,lag,r,mode=f.stem.split('-')
    for line in ls:
        x=line.split('\t')
        if x[0]!='PANEL':continue
        _,_,source,profile,sessions,*nums=x
        rows[lane,lag,source,profile,sessions,mode][int(r)]=tuple(map(int,nums))
print("lane\trequested_delay_us\tinput\tprofile\twide_clients\tmode\tn\twall_ratio\tp95_4KiB_ratio\treads_ratio\tbytes_ratio\thelper_runs\tgrants\tdecoded_bytes")
for (l,d,s,p,c,m),trials in sorted(rows.items()):
    base=rows.get((l,d,s,p,c,'off'),{})
    ids=sorted(set(base)&set(trials))
    if not ids:continue
    med=statistics.median
    ratio=lambda i: round(med(trials[k][i]/base[k][i] for k in ids if base[k][i]),4) if any(base[k][i] for k in ids) else '-'
    print(l,d,s,p,c,m,len(ids),*(ratio(i) for i in [0,2,4,5]),*(int(med(trials[k][i] for k in ids)) for i in [6,7,8]),sep='\t')
