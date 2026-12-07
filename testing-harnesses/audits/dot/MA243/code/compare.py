import csv,sys,statistics
from collections import defaultdict
csvfile,logfile=sys.argv[1:]
aliases={'hash':'hash','hash-copy':'hash','fit':'fit-guard','soft':'soft-birth','walk':'walk'}
with open(csvfile) as f:
    data={(r['shape'],r['policy'],int(r['expired'])):r for r in csv.DictReader(f) if r['cap_kib']=='256'}
observations=defaultdict(list)
allocs={}
for l in open(logfile):
    a=l.split()
    if a[:1]==['MA243ALLOC']:
        _,s,m,e,n,b,p,span=a
        e,n,b,p,span=map(int,(e,n,b,p,span))
        r=data.get((s,aliases[m],e))
        if r:
            assert (n,p)==(int(r['files']),int(r['bytes']))
            assert b>=p
        else:
            assert n==b==p==0
        allocs[s,m,e]=b
        print('allocation',s,m,e,n,b,p,span)
    elif a[:1]==['MA243IO']:
        _,s,m,e,rep,v,b,o,t=a
        e,rep,v,b,o,t=map(int,(e,rep,v,b,o,t))
        r=data[s,aliases[m],e]
        assert (v,b,o)==(int(r['visits']),int(r['raw']),int(r['opens']))
        observations[s,m,e].append(t/1e6)
assert len(allocs)==165
assert sum(map(len,observations.values()))==270
for k,v in sorted(observations.items()):
    print('warm_ms',*k,statistics.median(v),min(v),max(v))
