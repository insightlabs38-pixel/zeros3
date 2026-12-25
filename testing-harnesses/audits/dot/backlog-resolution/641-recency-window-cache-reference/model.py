"""Trace-driven local archive resource allocation sensitivity, no production policy."""
import collections,itertools,json,math,re,sys,pathlib
MiB=1<<20
source=pathlib.Path(sys.argv[1]).read_text()
traces={}
for line in source.splitlines():
    m=re.search(r'exact_actual_trace mode=(\S+) entries=(\[.*\])',line)
    if m:traces[m.group(1)]=json.loads(m.group(2))
assert set(traces)=={'broad','hot-shift','scan-then-hot','reverse-hot-shift'},list(traces)
# Same healthy controlled per-file bound, byte-bound LRU / bounded aged admission as study635.
def trial(events,budget,policy):
    lru=[];freq={};held=peak=hits=misses=decoded=stored=0
    def key(e):return tuple(e[:2])
    def score(e):
        f=freq.get(key(e),0)
        return f*e[3]/max(1,e[2]) if policy=='weighted' else f
    for i,e in enumerate(events,1):
        a,k,raw,coded=e
        if policy!='lru':
            if i%32==0:freq={k:v//2 for k,v in freq.items() if v>1}
            if len(freq)>=1024:freq.clear()
            freq[key(e)]=min(15,freq.get(key(e),0)+1)
        idx=next((j for j,v in enumerate(lru) if key(v)==key(e)),None)
        if idx is not None:
            hits+=1;lru.append(lru.pop(idx));continue
        misses+=1;decoded+=raw;stored+=coded
        if raw>budget:continue
        inner=[j for j,x in enumerate(lru) if x[0]==a]
        if policy=='lru':
            if len(inner)>=12:held-=lru.pop(inner[0])[2]
            while held+raw>budget and lru:held-=lru.pop(0)[2]
        else:
            free=budget-held;victims=[];blocked=False
            if len(inner)>=12:
                j=min(inner,key=lambda j:score(lru[j]))
                if score(e)<=score(lru[j]):continue
                victims.append(j);free+=lru[j][2]
            while free<raw:
                candidates=[j for j in range(len(lru)) if j not in victims]
                if not candidates:blocked=True;break
                j=min(candidates,key=lambda j:score(lru[j]))
                if score(e)<=score(lru[j]):blocked=True;break
                victims.append(j);free+=lru[j][2]
            if blocked:continue
            for j in sorted(victims,reverse=True):held-=lru.pop(j)[2]
        lru.append(e);held+=raw;peak=max(peak,held)
        assert held<=budget
    return hits,misses,decoded,stored,peak
# Cross-check exact source reference metrics before any new analysis.
checks=0
for line in source.splitlines():
    m=re.search(r'modeled aggregate mode=(\S+) budget=(\d+) hits=(\d+) misses=(\d+) decoded=(\d+) stored=(\d+) peak_raw_cache=(\d+)',line)
    if m:
        mode,b,*actual=m.groups();assert trial(traces[mode],int(b),'lru')==tuple(map(int,actual)),(mode,b)
        checks+=1
    m=re.search(r'modeled admission mode=(\S+) weighted=(true|false) budget=(\d+) hits=(\d+) misses=(\d+) decoded=(\d+) stored=(\d+) peak_raw_cache=(\d+)',line)
    if m:
        mode,w,b,*actual=m.groups();assert trial(traces[mode],int(b),'weighted' if w=='true' else 'frequency')==tuple(map(int,actual)),(mode,b,w)
        checks+=1
assert checks==48,checks
print('exact prior trace-model crosschecks',checks)
# A recency window allows new hot blocks to establish observations before
# competing with the main admission cache. Explicit variable-size utility cost.
# This reference uses exact trace classes where the native per-file bound
# cannot be exceeded even if all distinct referenced blocks are resident.
for trace in traces.values():
    per=collections.defaultdict(set)
    for a,k,r,c in trace:per[a].add(k)
    assert max(map(len,per.values()))<=12
def window_trial(events,budget,portion,metric):
    wc=max(4*MiB,int(budget*portion));mc=budget-wc
    assert 0<wc<budget
    win=[];main=[];wbytes=mbytes=hits=misses=decoded=stored=peak=0
    freq={}
    def key(e):return tuple(e[:2])
    def score(e):
        cost=e[2] if metric=='decoded' else e[3]
        return freq.get(key(e),0)*cost
    def admit(e):
        nonlocal mbytes
        if e[2]>mc:return
        free=mc-mbytes;victims=[]
        while free<e[2]:
            avail=[j for j in range(len(main)) if j not in victims]
            if not avail:return
            j=min(avail,key=lambda k:(score(main[k])/max(1,main[k][2]),k))
            victims.append(j);free+=main[j][2]
        if victims and score(e)<=sum(score(main[j]) for j in victims):return
        for j in sorted(victims,reverse=True):mbytes-=main.pop(j)[2]
        main.append(e);mbytes+=e[2]
    for i,e in enumerate(events,1):
        k=key(e)
        if i%32==0:freq={k:v//2 for k,v in freq.items() if v>1}
        if len(freq)>=1024:freq.clear()
        freq[k]=min(15,freq.get(k,0)+1)
        idx=next((j for j,v in enumerate(win) if key(v)==k),None)
        if idx is not None:
            hits+=1;win.append(win.pop(idx))
        else:
            idx=next((j for j,v in enumerate(main) if key(v)==k),None)
            if idx is not None:
                hits+=1;main.append(main.pop(idx))
            else:
                misses+=1;decoded+=e[2];stored+=e[3]
                if e[2]>wc:
                    admit(e)
                else:
                    while wbytes+e[2]>wc and win:
                        v=win.pop(0);wbytes-=v[2];admit(v)
                    win.append(e);wbytes+=e[2]
        assert wbytes<=wc and mbytes<=mc and len({key(e) for e in win+main})==len(win)+len(main)
        peak=max(peak,wbytes+mbytes)
    return hits,misses,decoded,stored,peak
scenarios={
 'half-cold':({k:v[:len(v)//2] for k,v in traces.items()},{k:v[len(v)//2:] for k,v in traces.items()}),
 'scan-to-shift':({k:traces[k] for k in ['broad','scan-then-hot']},{k:traces[k] for k in ['hot-shift','reverse-hot-shift']}),
 'shift-to-scan':({k:traces[k] for k in ['hot-shift','reverse-hot-shift']},{k:traces[k] for k in ['broad','scan-then-hot']}),
}
variants=[(p,m) for p in [0.125,0.25,0.5] for m in ['decoded','stored']]
def measure(t,b,variant):
    if variant[0]=='base':return trial(t,b,variant[1])
    return window_trial(t,b,*variant)
def objective(ts,b,variant):
    vals=[measure(t,b,variant) for t in ts.values()]
    return sum(v[2] for v in vals)
for name,(train,held) in scenarios.items():
    for mib in [16,32,64,128]:
        b=mib*MiB
        best=min(variants,key=lambda v:objective(train,b,v))
        hbase=min([('base','lru'),('base','frequency'),('base','weighted')],key=lambda v:objective(train,b,v))
        print(f'split={name} budget_mib={mib} frozen_window={best} frozen_baseline={hbase} train_window={objective(train,b,best)} train_baseline={objective(train,b,hbase)}')
        for k,t in held.items():
            lru=measure(t,b,('base','lru'));freq=measure(t,b,('base','frequency'));weight=measure(t,b,('base','weighted'));candidate=measure(t,b,best)
            print(f'holdout split={name} budget_mib={mib} mode={k} lru={lru} frequency={freq} weighted={weight} window={candidate} frozen_base={measure(t,b,hbase)}')
