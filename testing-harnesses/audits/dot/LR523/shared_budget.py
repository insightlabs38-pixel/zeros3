"""Shadow budget model. Costs are arbitrary relative units, not measured latency."""
from collections import OrderedDict
import random
import heapq

KiB=1024
MiB=KiB*KiB
TOTAL=8*MiB
SPLITS=(.05,.125,.25,.5,.75)

class LRU:
    def __init__(self,cap):
        self.cap=cap
        self.data=OrderedDict()
        self.use=0
    def set_bound(self,cap):
        self.cap=cap
        while self.use>cap:
            _,v=self.data.popitem(last=False)
            self.use-=v
    def hit(self,key,size):
        if key in self.data:
            self.data.move_to_end(key)
            return True
        if size<=self.cap:
            while self.use+size>self.cap:
                _,v=self.data.popitem(last=False)
                self.use-=v
            self.data[key]=size
            self.use+=size
        return False

def trace(phase,seed):
    r=random.Random(523+seed)
    for i in range(4096):
        if phase=="scattered":
            key=r.randrange(192)
            index_size=96*KiB if key%6 else 512*KiB
            block=r.randrange(128)
        elif phase=="index-hot":
            key=r.randrange(8) if r.random()<.80 else r.randrange(40)
            index_size=224*KiB if key%3 else 768*KiB
            block=r.randrange(64)
        elif phase=="data-hot":
            key=r.randrange(4)
            index_size=96*KiB
            block=r.randrange(128) if r.random()<.90 else r.randrange(1024)
        elif phase=="compact-index":
            key=r.randrange(8) if r.random()<.80 else r.randrange(40)
            index_size=(224*KiB if key%3 else 768*KiB)//4
            block=r.randrange(64)
        else:
            raise ValueError(phase)
        yield (phase,key),index_size,block

def plan(phases,splits):
    m,d=LRU(0),LRU(0)
    acc=[]
    for (kind,seed),ratio in zip(phases,splits):
        n=int(TOTAL*ratio)
        m.set_bound(n);d.set_bound(TOTAL-n)
        mf=df=0
        for key,sz,block in trace(kind,seed):
            mf+=not m.hit(key,sz)
            df+=not d.hit((key,block),16*KiB)
        acc.append((mf,df))
    return acc

def best(phase,metadata_cost,remote_cost):
    return min(SPLITS,key=lambda r:sum(x*w for x,w in zip(plan([phase],[r])[0],(metadata_cost,remote_cost))))

class Weighted:
    def __init__(self,cap):
        self.cap=cap
        self.use=0
        self.seq=0
        self.heap=[]
        self.active={}
        self.L=0.
    def hit(self,key,size,cost):
        old=self.active.get(key)
        if old:
            assert old[0]==size
        elif size>self.cap:
            return False
        else:
            while self.use+size>self.cap:
                h,stamp,k=heapq.heappop(self.heap)
                info=self.active.get(k)
                if info and info[1]==stamp:
                    self.L=h
                    self.use-=info[0]
                    del self.active[k]
            self.use+=size
        self.seq+=1
        self.active[key]=(size,self.seq)
        heapq.heappush(self.heap,(self.L+cost/size,self.seq,key))
        return old is not None

def pooled(phases,mc,dc,weight):
    if weight:
        lru=Weighted(TOTAL)
        fetch=lambda key,sz,c:lru.hit(key,sz,c)
    else:
        lru=LRU(TOTAL)
        fetch=lambda key,sz,c:lru.hit(key,sz)
    mf=df=0
    for phase,seed in phases:
        for key,ms,block in trace(phase,seed):
            mf+=not fetch(("m",key),ms,mc)
            df+=not fetch(("b",key,block),16*KiB,dc)
    return mf,df

def main():
    seq=tuple(zip(("index-hot","data-hot","scattered","compact-index","data-hot","index-hot"),range(6)))
    print("meta_cost remote_cost policy meta_split miss_meta miss_data cost")
    for mc,dc in ((3,20),(12,20),(24,20)):
        bests=[best(p,mc,dc) for p in seq]
        for nm,values in [("fixed", [r]*len(seq)) for r in SPLITS]+[("oracle",bests),("one-phase-lag",[.125]+bests[:-1])]:
            out=plan(seq,values)
            m,d=map(sum,zip(*out))
            print(mc,dc,nm,','.join(str(x) for x in values),m,d,mc*m+dc*d)
        for policy in ("shared-LRU","relative-cost"):
            m,d=pooled(seq,mc,dc,policy=="relative-cost")
            print(mc,dc,policy,"-",m,d,mc*m+dc*d)

if __name__=="__main__":
    main()
