from collections import OrderedDict
from dataclasses import dataclass
from random import Random
import csv,sys
@dataclass
class Row:
    credit:float
    since:int
    mask:int=0
    cost:float=1
def earn(r,c,clock,h):
    r.credit+=c
    age=clock-r.since
    if age>4*h:r.credit/=2;r.since=clock-age//2
def worth(r,clock,h):
    return r.credit/max(r.mask.bit_count(),1)/(clock-r.since+h)
def trace(kind,seed):
    rng=Random(seed)
    for i in range(24000):
        phase=i//6000
        if kind=="scan": hot=(i%10<7); shift=0
        elif kind=="shift": hot=(i%10<8);shift=(phase%2)*512
        elif kind=="mixed": hot=(i%10<8);shift=(phase%2)*256
        else: hot=False;shift=0
        if hot:
            obj=shift+rng.randrange(64 if kind!="mixed" else 192)
            idx=rng.randrange(16) if kind=="mixed" else rng.randrange(4)
            run=1 if rng.random()<.85 else 4
        elif kind=="uniform":
            obj=rng.randrange(1024);idx=rng.randrange(16);run=rng.choice((1,1,4,8))
        else:
            obj=2048+(i//16)%2048;idx=(i%16)//4*4;run=4
        yield obj,idx,run
def replay(events,memcap,diskcap,bdp,policy):
    mem=OrderedDict();disk={};pages=clock=globalclock=0;mh=dh=remote=0;cost=0
    for obj,idx,run in events:
        for j in range(idx,idx+run):
            globalclock+=1
            key=obj,j;dk=obj,j//8;bit=1<<(j%8);c=1+bdp/run
            dc=globalclock if policy in ("shared","shared-weighted") else clock
            if key in mem:
                mh+=1
                r=mem[key];mem.move_to_end(key);earn(r,r.cost,globalclock,memcap)
                if policy in ("shared","shared-weighted") and dk in disk and disk[dk].mask&bit:
                    earn(disk[dk],c,dc,diskcap)
                continue
            clock+=1;dc=globalclock if policy in ("shared","shared-weighted") else clock
            disk_hit=dk in disk and disk[dk].mask&bit
            if disk_hit:
                dh+=1;earn(disk[dk],c,dc,diskcap)
            else:
                remote+=1;cost+=c
                r=disk.get(dk)
                if r is None and pages+8>diskcap and disk:
                    low=min(worth(v,dc,diskcap) for v in disk.values())
                    admit=c/diskcap>=2*low
                else:admit=True
                if admit:
                    while pages+1>diskcap:
                        victims=[x for x in disk if x!=dk]
                        if not victims:admit=False;break
                        v=min(victims,key=lambda k:(worth(disk[k],dc,diskcap),k))
                        pages-=disk[v].mask.bit_count();del disk[v]
                    if admit:
                        r=disk.setdefault(dk,Row(0,dc))
                        r.mask|=bit;pages+=1;earn(r,c,dc,diskcap)
            # A newly retained memory page saves disk service when durable cache holds it;
            # otherwise it saves its modeled remote transfer. This is a hypothesis.
            mcost=1 if dk in disk and disk[dk].mask&bit else c
            mem[key]=Row(mcost,globalclock,1,mcost)
            if len(mem)>memcap:
                if policy in ("weighted","shared-weighted"):
                    # Penalize scan pages but keep O(16) victim work and impose no extra capacity.
                    candidates=list(mem.keys())[:16]
                    v=min(candidates,key=lambda k:(worth(mem[k],globalclock,memcap),k))
                    del mem[v]
                else:mem.popitem(last=False)
            assert pages<=diskcap and len(mem)<=memcap
    return mh,dh,remote,cost
if __name__=="__main__":
    out=csv.writer(sys.stdout);out.writerow(("trace","seed","memcap","diskcap","bdp","policy","mem_hits","disk_hits","remote_pages","remote_cost"))
    for kind in ("scan","shift","mixed","uniform"):
      for seed in (7,173):
       events=list(trace(kind,seed))
       for memcap,diskcap in ((64,256),(128,512)):
        for bdp in (8,64):
         for policy in ("stock","shared","weighted","shared-weighted"):
          out.writerow((kind,seed,memcap,diskcap,bdp,policy,*replay(events,memcap,diskcap,bdp,policy)))
