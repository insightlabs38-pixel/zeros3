from collections import OrderedDict, defaultdict
import csv, pathlib, sys
MASK=(1<<64)-1
SKETCH=24704
def key_hash(k):
    g,p,h=k
    v=(g*0x9e3779b97f4a7c15+p*0xff51afd7ed558ccd)&MASK
    if h:v^=0xc4ceb9fe1a85ec53
    return v
def shard(k):return (key_hash(k)>>32)%16
def slot(k):
    # 998 slot omits hist salt (full key stored); actual current-only trace.
    g,p,h=k
    v=(g*0x9e3779b97f4a7c15+p*0xff51afd7ed558ccd)&MASK
    return (v^(v>>29))%64
def replay(ev,budget,policy):
    adaptive=policy==1
    cap=(budget-(SKETCH if adaptive else 0))//16
    maps=[OrderedDict() for _ in range(16)]
    held=[0]*16; counts=[[(None,0)]*64 for _ in range(16)]; epochs=[0]*16
    misses=read=0
    for k,n,scan in ev:
        s=shard(k);m=maps[s];slots=counts[s]
        if adaptive:
            epochs[s]+=1
            if epochs[s]%128==0:
                for i,(old,c) in enumerate(slots):slots[i]=(old,c//2)
            i=slot(k);old,c=slots[i]
            c=min(15,c+1) if old==k else 1
            slots[i]=(k,c)
        if k in m:
            assert m[k]==n
            m.move_to_end(k);continue
        misses+=1;read+=n
        if n>cap:continue
        if policy==2 and scan and held[s]+n>cap:continue
        if adaptive and held[s]+n>cap and m:
            victim=next(iter(m));old,c0=slots[slot(victim)]
            if c<=(c0 if old==victim else 0):continue
        m[k]=n;held[s]+=n
        while held[s]>cap:
            _,v=m.popitem(last=False);held[s]-=v
    return misses,read,sum(held)+(SKETCH if adaptive else 0)
p=pathlib.Path(sys.argv[1]);traces=defaultdict(list)
for r in csv.DictReader(p.open(),delimiter='\t'):
    k=(int(r['gen']),int(r['page']),r['hist']=='true');n=int(r['bytes']);traces[int(r['pattern'])].append((k,n,r['scan']=='true'))
print('pattern\tbudget\trequests\tunique_pages\tpolicy\tmisses\tread_bytes\tretained_plus_sketch')
for pat,ev in sorted(traces.items()):
    for budget in [512<<10,1<<20,2<<20,32<<20]:
        for policy in [0,1,2]:
            m,r,h=replay(ev,budget,policy)
            print(pat,budget,len(ev),len(set(k for k,n,scan in ev)),policy,m,r,h,sep='\t')
