"""Replay actual signed event receipts; no synthetic read cost is invented."""
import re, pathlib
def micro(s):
    for unit,scale in [('ns',.001),('µs',1),('ms',1000),('s',1_000_000)]:
        if s.endswith(unit):return int(float(s[:-len(unit)])*scale)
    raise ValueError(s)
raw=pathlib.Path('run93/extended-panel.txt').read_text()
cost={}
for line in raw.splitlines():
    m=re.search(r'marginal object=(\d+).*delta=(-?\d+).*settled_cpu=(\S+).*direct_archive_cpu=(\S+) direct_plain_cpu=(\S+)',line)
    if m:cost[int(m[1])]=(max(0,int(m[2])),micro(m[3]),max(0,micro(m[4])-micro(m[5])),micro(m[5]))
assert len(cost)==3
traces={}
for line in raw.splitlines():
    m=re.search(r'trace=(\S+) budget=(\d+) epoch=(\d+) object=(\d+) wall=\S+ cpu=(\S+) hits=(\d+) misses=(\d+) spans_kept=(\d+)',line)
    if m:traces.setdefault((m[1],int(m[2])),[]).append((int(m[3]),int(m[4]),micro(m[5]),int(m[6])))
for budget in (0,2097152,67108864):
    arc=traces['archive',budget];plain=traces['materialized',budget]
    assert len(arc)==len(plain)==28 and all(a[:2]==b[:2] for a,b in zip(arc,plain))
    for price in (1024,4096,16384):
        for mode in ('requests','expensive-misses','persistent-post-prime'):
            seen=[0]*3;counts=[0]*3;streak=[0]*3;prev=[0]*3;pinned=set();admitted=[];score=0
            base=sum(a[2]*price//1000 for a in arc)
            allpin=sum(p[2]*price//1000 for p in plain)+sum(v[0]*8//4+v[1]*price//1000 for v in cost.values())
            for epoch in range(8):
                for i,(storage,rewrite,delta,plain_cpu) in cost.items():
                    if i in pinned:continue
                    benefit=4*counts[i]*delta*price//1000
                    expense=storage+rewrite*price//1000
                    if benefit>expense and delta>0 and (mode!='persistent-post-prime' or prev[i]>0):
                        streak[i]+=1
                    else:streak[i]=0
                    if streak[i]>=2:
                        pinned.add(i);admitted.append((epoch,i));score+=rewrite*price//1000
                score+=sum(cost[i][0]//4 for i in pinned)
                observed=[0]*3
                for a,p in zip(arc,plain):
                    e,i,cpu,hits=a
                    if e!=epoch:continue
                    score+=(p[2] if i in pinned else cpu)*price//1000
                    seen[i]+=1
                    expensive=hits==0 and cpu>cost[i][3]+cost[i][2]//2
                    if mode=='requests' or (expensive and (mode!='persistent-post-prime' or seen[i]>2)):observed[i]+=1
                for i in range(3):counts[i]=min(65535,counts[i]*3//4+observed[i])
                prev=observed
            print(f'budget={budget} price={price} mode={mode} archive={base} all_materialized={allpin} adaptive={score} admitted={admitted}')
