import csv, statistics, sys
from collections import defaultdict

csv_name, placement, extents = sys.argv[1:]
with open(csv_name) as f:
    model = {(r['shape'],r['policy'],int(r['expired'])):r for r in csv.DictReader(f) if r['cap_kib']=='256'}
timing = defaultdict(list)
for l in open(placement):
    x=l.split()
    if x[:1]==['MA241ALLOC']:
        _,s,p,e,n,b=x
        r=model.get((s,p.removesuffix('-copy'),int(e)))
        if r:
            assert int(n)==int(r['files']) and int(b)>=int(r['bytes'])
            print('allocation',s,p,e,int(b),int(r['bytes']))
        else:
            assert n==b=='0'
    elif x[:1]==['MA241IO']:
        _,s,p,e,rep,c,v,b,o,t=x
        r=model[s,p.removesuffix('-copy'),int(e)]
        assert int(v)==int(r['visits']) and int(b)==int(r['logical_raw'])
        assert int(o)==(int(r['fifo8_opens']) if int(c) else int(v))
        timing[s,p,int(e),int(c)].append(int(t)/1e6)
for l in open(extents):
    x=l.split()
    if x[:1]==['MA241EXT']:
        _,p,e,b,regions,ext=x
        r=model.get(('wide-holdout',p,int(e)))
        assert int(regions)==(int(r['bytes']) if r else 0)
        print('extents',p,e,b,regions,ext)
for k,v in sorted(timing.items()):
    print('timing_ms',*k,statistics.median(v),min(v),max(v))
