"""0/3 EQ, 1 EO, 2 EW. Cumulative bytes per GET. An EO hit
measures a nominal program, View delivery counts bytes actually handed out.
Stage includes optional ahead supply. Check exact drain on completion."""
from pathlib import Path
from statistics import median
import sys
orders=['0132','1203','2310','3021','2310','3021','0132','1203']
work='offers lookups reused self usedSpan filled ahead wire inflated ownB peerB stagedB deliveryB chargedB refused frontB skippedB fronts requestB freshB'.split()
fields='cpuUSop wallMS p99 first95 heapBop packBop diskR diskW used evict throttle'.split()+work
def report(path):
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1 and sum(l.startswith('probe=after') for l in lines)==1
    rows={}
    seen=[]
    specs={}
    for line in lines:
        v=dict(w.split('=',1) for w in line.split() if '=' in w)
        if line.startswith('diagnostic='):group=v['diagnostic']
        if line.startswith('order='):
            r=v
            b,t,m,h=[int(v[k]) for k in ('order','turn','mode','step')]
            if not h:prev=0
            assert orders[b][t]==str(m)
            assert specs.setdefault(h,v['spec'])==v['spec']
            seen.append((b,t,h))
        if line.startswith(('work ','periods=')):r.update(v)
        if line.startswith('cache={'):
            w=dict(x.split(':',1) for x in line[7:-1].split())
            r['used']=int(w['Bytes'])
            assert int(w['Corrupt'])==0 and r['used']<=int(w['Budget'])
            r['evict']=int(w['Evictions'])-prev
            prev=int(w['Evictions'])
        if line.startswith('case='):
            assert r['spec']==v['case']
            r.update(v)
            n=int(v['case'].split('/')[-1])
            for k in work+['evict','diskR','diskW']:r[k]=int(r[k])/n
            if m==1:assert r['chargedB']==r['refused']==0
            if m!=2:assert r['frontB']==0
            assert r['skippedB']<=r['frontB'] and r['freshB']<=r['requestB']
            assert abs(r['ownB']+r['peerB']-r['deliveryB'])<1e-6
            assert r['stagedB']+r['frontB']<=r['deliveryB']+1e-6 and r['deliveryB']<=r['chargedB']
            assert r['reused']+r['self']<=r['lookups']+1e-7 and r['ahead']<=r['filled']
            r['throttle']=int(r['throttled'])/max(1,int(r['periods']))
            rows[h,b,m]=r
    steps=1 if group=='cold' else 3
    assert seen==[(b,t,h) for b in range(8) for t in range(4) for h in range(steps)]
    for h,spec in specs.items():
        print(group,h,spec)
        print('mode',*fields)
        def vec(m,k):return [float(rows[h,b,m][k]) for b in range(8)]
        for m in range(4):
            print(m,*(round(median(vec(m,k)),3) for k in fields))
        print('pair metric median lower first last blocks')
        for a,b in [(3,0),(1,0),(2,0),(2,1)]:
            for k in ('cpuUSop','p99','heapBop','filled','inflated','usedSpan','deliveryB','frontB','requestB','freshB'):
                av,bv=vec(a,k),vec(b,k)
                ratio=k in ('cpuUSop','p99','heapBop')
                x=[i/j if ratio else i-j for i,j in zip(av,bv)]
                first=[i for i,w in zip(x,orders) if w.index(str(a))<w.index(str(b))]
                last=[i for i,w in zip(x,orders) if w.index(str(a))>w.index(str(b))]
                print(str(a)+'/'+str(b),k if ratio else k+'Delta',round(median(x),3),sum(v<ratio for v in x),
                      *(round(v,3) for v in [median(first),median(last),*x]))
for p in sys.argv[1:]:report(p)
