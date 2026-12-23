"""Reference cache policy simulation, not a native change.
A successful append changes the manifest digest but transfers its state to the
same logical stream. Trace keys represent this verified replacement continuity.
Count full base reread only on a noninitial cache miss. No native timing claim.
"""
from collections import OrderedDict
import heapq, random, statistics
CAP=4096

class LRU:
    def __init__(self,c): self.c=c;self.q=OrderedDict()
    def access(self,x,cost):
        hit=x in self.q
        self.q[x]=None;self.q.move_to_end(x)
        if len(self.q)>self.c:self.q.popitem(last=False)
        return hit
    def size(self):return len(self.q)

class SLRU:
    def __init__(self,c,ghost=False):
        self.c=c;self.a=OrderedDict();self.b=OrderedDict();self.g=OrderedDict();self.ghost=ghost
    def access(self,x,cost):
        hit=x in self.a or x in self.b
        if x in self.a:self.a.pop(x);self.b[x]=None
        elif x in self.b:self.b.move_to_end(x)
        elif self.ghost and x in self.g:self.g.pop(x);self.b[x]=None
        else:self.a[x]=None
        while len(self.b)>3*self.c//4:
            y,_=self.b.popitem(last=False);self.a[y]=None
        while len(self.a)+len(self.b)>self.c:
            y,_=self.a.popitem(last=False)
            if self.ghost:
                self.g[y]=None;self.g.move_to_end(y)
                while len(self.g)>self.c:self.g.popitem(last=False)
        return hit
    def size(self):return len(self.a)+len(self.b)

class ARC:
    def __init__(self,c):
        self.c=c;self.p=0;self.t1=OrderedDict();self.t2=OrderedDict();self.b1=OrderedDict();self.b2=OrderedDict()
    def replace(self,x):
        if self.t1 and (len(self.t1)>self.p or x in self.b2 and len(self.t1)==self.p):
            y,_=self.t1.popitem(last=False);self.b1[y]=None
        elif self.t2:
            y,_=self.t2.popitem(last=False);self.b2[y]=None
        elif self.t1:
            y,_=self.t1.popitem(last=False);self.b1[y]=None
    def access(self,x,cost):
        if x in self.t1:self.t1.pop(x);self.t2[x]=None;return True
        if x in self.t2:self.t2.move_to_end(x);return True
        if x in self.b1:
            self.p=min(self.c,self.p+max(1,len(self.b2)//len(self.b1)))
            self.replace(x);self.b1.pop(x);self.t2[x]=None
        elif x in self.b2:
            self.p=max(0,self.p-max(1,len(self.b1)//len(self.b2)))
            self.replace(x);self.b2.pop(x);self.t2[x]=None
        else:
            if len(self.t1)+len(self.b1)==self.c:
                if len(self.t1)<self.c:
                    self.b1.popitem(last=False);self.replace(x)
                else:self.t1.popitem(last=False)
            elif len(self.t1)+len(self.t2)+len(self.b1)+len(self.b2)>=self.c:
                if len(self.t1)+len(self.t2)+len(self.b1)+len(self.b2)==2*self.c:self.b2.popitem(last=False)
                self.replace(x)
            self.t1[x]=None
        assert len(self.t1)+len(self.t2)<=self.c
        assert len(self.t1)+len(self.t2)+len(self.b1)+len(self.b2)<=2*self.c
        return False
    def size(self):return len(self.t1)+len(self.t2)

class GreedyDualCost:
    """Equal-sized cache states, rank by estimated logical reread bytes;
    aging floor changes on eviction. Model cost is not measured decode CPU."""
    def __init__(self,c):
        self.c=c;self.q={};self.h=[];self.age=0;self.seq=0
    def access(self,x,cost):
        hit=x in self.q
        self.seq+=1
        v=(self.age+max(1,cost),self.seq,x)
        self.q[x]=v;heapq.heappush(self.h,v)
        while len(self.q)>self.c:
            p,n,k=heapq.heappop(self.h)
            if self.q.get(k)!=(p,n,k):continue
            del self.q[k];self.age=p
        if len(self.h)>4*self.c:
            self.h=list(self.q.values());heapq.heapify(self.h)
        return hit
    def size(self):return len(self.q)

def trace_scan():
    for w in range(64):
        yield ("hot",w,0,1<<20)
        yield ("hot",w,1<<20,1024)
    for w in range(4224):yield ("cold",w,0,1024)
    for w in range(64):yield ("hot",w,(1<<20)+1024,1024)
    for w in range(4208,4224):yield ("cold",w,1024,1024)

def trace_shift(big=False):
    n=3072;initial=1<<20 if big else 1024
    for w in range(n):
        yield ("old",w,0,initial)
        yield ("old",w,initial,1024)
    for w in range(n):yield ("new",w,0,initial)
    for r in range(2):
        for w in range(n):yield ("new",w,initial+r*1024,1024)

def trace_uniform():
    for r in range(3):
        for w in range(4224):yield ("uniform",w,r*1024,1024)

def trace_random(seed):
    r=random.Random(seed);sizes={}
    # Different temporal locality and write lengths in each phase. Large cold
    # roots are included so byte-weighted vs count objectives can disagree.
    for phase in range(4):
        hot_start=phase*1400
        for _ in range(18000):
            if r.random()<.68:w=hot_start+int(r.random()**3*1600)
            else:w=r.randrange(12000)
            key=("mixed",w);before=sizes.get(key,0)
            length=(1<<20) if before==0 and (w%19==0) else (1024 if w%7 else 4096)
            sizes[key]=before+length
            yield (key[0],key[1],before,length)

def run(tr,cache):
    missed=0;read=0;maxsize=0;cmiss=0
    for a,b,old,new in tr:
        hit=cache.access((a,b),old+new)
        if not hit and old:missed+=1;read+=old
        if not hit:cmiss+=1
        maxsize=max(maxsize,cache.size())
    return missed,read,cmiss,maxsize

def main():
    traces={"native-scan":list(trace_scan()),"native-shift-small":list(trace_shift()),"held-shift-large":list(trace_shift(True)),"uniform":list(trace_uniform()),"held-random-17":list(trace_random(17)),"held-random-47":list(trace_random(47))}
    for name,tr in traces.items():
        print(name,len(tr))
        for label,make in [("LRU",lambda:LRU(CAP)),("SLRU",lambda:SLRU(CAP)),("ghost",lambda:SLRU(CAP,True)),("ARC",lambda:ARC(CAP)),("GreedyDualCost",lambda:GreedyDualCost(CAP)),("LRU8192",lambda:LRU(CAP*2))]:
            print(label,run(tr,make()))
if __name__=="__main__":main()
