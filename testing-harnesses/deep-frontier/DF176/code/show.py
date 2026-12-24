import json,sys,collections,statistics as st
R=collections.defaultdict(lambda: collections.defaultdict(list))
for f in sys.argv[1:]:
    for l in open(f):
        r=json.loads(l); op=r['op']
        if op=='capture': op+=' first' if r['state']==1 else ' later'
        for k,v in r.items():
            if k not in('history','round','arm','op','state'): R[(r['history'],op,r['arm'])][k].append((r['round'],v))
for k,d in sorted(R.items()):
    out={}
    for m,v in d.items():
        per=collections.defaultdict(float)
        for rnd,x in v: per[rnd]+=x
        out[m]=round(st.median(per.values()),3)
    print(*k,out)
