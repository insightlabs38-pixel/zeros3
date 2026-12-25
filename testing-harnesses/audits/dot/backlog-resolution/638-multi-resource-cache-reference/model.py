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
names=sorted(traces)
training={n:x[:len(x)//2] for n,x in traces.items()}
holdout={n:x[len(x)//2:] for n,x in traces.items()}
# Cold-start each half separately; this does not extrapolate per-tenant steady-state
# throughput or actual service CPU. Rates and overheads explicitly hypothetical.
def curve(events,budgets,policy,overhead):
    out={}
    for n,trace in events.items():
        out[n]={}
        for units in budgets:
            h,m,d,s,p=trial(trace,units*8*MiB,policy)
            out[n][units]=(d/len(trace)+overhead,s/len(trace)+4096)
    return out
def compositions(total,n,minimum=1):
    if n==1:
        if total>=minimum:yield (total,)
        return
    for x in range(minimum,total-minimum*(n-1)+1):
        for more in compositions(total-x,n-1,minimum):yield (x,*more)
def fair(curves,total,cpu,io):
    eq=total//len(names);assert eq*len(names)==total
    base={n:min(cpu/len(names)/curves[n][eq][0],io/len(names)/curves[n][eq][1]) for n in names}
    def factor(allocation):
        needcpu=sum(base[n]*curves[n][a][0] for n,a in zip(names,allocation))
        needio=sum(base[n]*curves[n][a][1] for n,a in zip(names,allocation))
        return min(cpu/needcpu,io/needio)
    best=max(compositions(total,len(names)),key=factor)
    return factor,best,factor(best),factor((eq,)*len(names))
for policy in ['lru','frequency','weighted']:
  for memory in [64,96,128]:
    units=memory//8;budgets=range(1,units+1)
    for overhead in [0,64*1024]:
      tr=curve(training,budgets,policy,overhead);ho=curve(holdout,budgets,policy,overhead)
      for cpu,io in [(400*MiB,20*MiB),(400*MiB,100*MiB),(200*MiB,500*MiB)]:
        _,chosen,train_gain,train_eq=fair(tr,units,cpu,io);hfactor,hbest,hgain,heq=fair(ho,units,cpu,io)
        actual=hfactor(chosen)
        print(f'policy={policy} total_mib={memory} overhead={overhead} cpu_hyp_mib_s={cpu//MiB} io_hyp_mib_s={io//MiB} train={chosen} train_gain={train_gain:.4f} train_equal={train_eq:.4f} holdout_gain={actual:.4f} holdout_equal={heq:.4f} holdout_best={hgain:.4f} holdout_allocation={hbest}')
