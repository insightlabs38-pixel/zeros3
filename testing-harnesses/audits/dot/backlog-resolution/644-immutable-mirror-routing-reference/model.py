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
# Read-only discrete service model. Real native event identities and
# compressed/decoded sizes, deliberately hypothetical timing/capacities.
def select(train,budget):
    cnt=collections.Counter(tuple(x[:2]) for x in train)
    entries={tuple(x[:2]):x for x in train}
    hot=set();used=0
    for k in sorted(cnt,key=lambda k:(-cnt[k],k)):
        stored=entries[k][3]
        if used+stored<=budget:
            hot.add(k);used+=stored
    return hot,used
def percentile(xs,p):
    xs=sorted(xs);return xs[min(len(xs)-1,math.ceil(p*len(xs))-1)]
def run(trace,hot,mode,interval_ms,fast,capacity,capacity_rtt,decode,slow_share):
    times=[];finish=[0.,0.];decode_slots=[0.,0.];reads=[0,0];offloads=mirror_seen=0
    arrivals=[i*interval_ms/1000 for i in range(len(trace))]
    # Two independent hypothetical devices; optional immutable identical copy
    # on the capacity tier. Same two shared decode workers in all arms.
    for arrival,event in zip(arrivals,trace):
        k=tuple(event[:2]);raw,coded=event[2:]
        sf=coded/(fast*MiB)+0.0001;sc=coded/(capacity*MiB)+capacity_rtt/1000
        ef=max(arrival,finish[0])+sf;ec=max(arrival,finish[1])+sc
        if k not in hot:dev=1
        elif mode=='exclusive' or mode=='mirror-fast':dev=0
        else:
            mirror_seen+=1
            # Tail guard: use the capacity copy only within a frozen fraction
            # of mirrored requests and if projected device finish is earlier.
            allowed=offloads+1 <= slow_share*mirror_seen+1e-12
            dev=1 if allowed and ec<ef else 0
            if dev==1:offloads+=1
        finish[dev]=ef if dev==0 else ec
        reads[dev]+=1
        slot=min(range(len(decode_slots)),key=lambda j:decode_slots[j])
        end=max(finish[dev],decode_slots[slot])+raw/(decode*MiB)
        decode_slots[slot]=end
        times.append((end-arrival)*1000)
    return (percentile(times,.95),percentile(times,.99),max(decode_slots)*1000,reads[0],reads[1],offloads)
for name,trace in sorted(traces.items()):
    train=trace[:len(trace)//2];held=trace[len(trace)//2:]
    for budget in [2,4,8]:
        hot,extra=select(train,budget*MiB)
        for arrival in [1,5,20]:
            for fast,cap,rtt,dec in [(700,300,0.5,500),(700,100,8,500),(150,500,1,1000),(700,300,0.5,100)]:
                baseline=run(held,hot,'exclusive',arrival,fast,cap,rtt,dec,0)
                static=run(held,hot,'mirror-fast',arrival,fast,cap,rtt,dec,0)
                assert baseline==static
                for guard in [0.15,0.35,1.0]:
                    alt=run(held,hot,'mirror',arrival,fast,cap,rtt,dec,guard)
                    print(f"mode={name} fast_budget_mib={budget} mirrored_extra_stored={extra} hot_blocks={len(hot)} arrival_ms={arrival} fast_hyp_mib_s={fast} capacity_hyp_mib_s={cap} capacity_hyp_rtt_ms={rtt} decode_hyp_mib_s={dec} max_slow_share={guard} baseline_p95_ms={baseline[0]:.5f} mirror_p95_ms={alt[0]:.5f} baseline_p99_ms={baseline[1]:.5f} mirror_p99_ms={alt[1]:.5f} baseline_finish_ms={baseline[2]:.5f} mirror_finish_ms={alt[2]:.5f} fast_reads={alt[3]} slow_reads={alt[4]} mirror_offloads={alt[5]}")
