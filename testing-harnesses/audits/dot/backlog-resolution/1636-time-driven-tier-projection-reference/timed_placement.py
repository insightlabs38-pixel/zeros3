"""Time-driven desired tier projection reference; not S3 Transition state.
Actual source bytes hashed into fixed pieces (not native CDC), synthetic roots/times.
"""
import collections,dataclasses,hashlib,heapq,random,sys,time
from pathlib import Path
@dataclasses.dataclass(frozen=True)
class Root:
    id:int; seq:int; scope:str; start:int; chunks:tuple
@dataclasses.dataclass(frozen=True)
class Policy:
    current:tuple; history:tuple; epoch:int
def tier(root,pol,now):
    a,b=getattr(pol,root.scope);age=now-root.start
    return 0 if age<a else 1 if age<b else 2
def next_time(root,pol,now):
    return min((root.start+d for d in getattr(pol,root.scope) if root.start+d>now),default=None)
def full(roots,pol,now):
    out={}
    for r in roots.values():
        t=tier(r,pol,now)
        for c in r.chunks:out[c]=min(t,out.get(c,2))
    return out
class Projection:
    def __init__(self,roots,pol,now):
        self.roots=dict(roots);self.pol=pol;self.now=now;self.shares=collections.defaultdict(lambda:[0,0,0]);self.targets={};self.active={};self.heap=[];self.events=0
        self.rebuild()
    def change(self,r,t,sign):
        for c in r.chunks:
            self.shares[c][t]+=sign
            assert self.shares[c][t]>=0
            v=self.shares[c]
            if not any(v):del self.shares[c];self.targets.pop(c,None)
            else:self.targets[c]=0 if v[0] else 1 if v[1] else 2
    def schedule(self,r):
        n=next_time(r,self.pol,self.now)
        if n is not None:heapq.heappush(self.heap,(n,r.id,r.seq,self.pol.epoch))
    def rebuild(self):
        self.shares.clear();self.targets.clear();self.active.clear();self.heap.clear()
        for r in self.roots.values():
            t=tier(r,self.pol,self.now);self.active[r.id]=t;self.change(r,t,1);self.schedule(r)
    def advance(self,now):
        if now<self.now:
            self.now=now;self.rebuild();return
        self.now=now
        while self.heap and self.heap[0][0]<=now:
            _,id,seq,epoch=heapq.heappop(self.heap);r=self.roots.get(id)
            if r is None or r.seq!=seq or epoch!=self.pol.epoch:continue
            self.events+=1;old=self.active[id];new=tier(r,self.pol,now)
            if old!=new:self.change(r,old,-1);self.change(r,new,1);self.active[id]=new
            self.schedule(r)
    def replace(self,r):
        old=self.roots.get(r.id)
        if old:
            assert r.seq>old.seq
            self.change(old,self.active.pop(r.id),-1)
        self.roots[r.id]=r;t=tier(r,self.pol,self.now);self.active[r.id]=t;self.change(r,t,1);self.schedule(r)
    def remove(self,id):
        old=self.roots.pop(id);self.change(old,self.active.pop(id),-1)
    def policy(self,pol):
        assert pol.epoch>self.pol.epoch
        self.pol=pol;self.rebuild()
    def effective(self):
        return self.targets
def main():
    chunks=[]
    for p in sys.argv[1:]:
        b=Path(p).read_bytes()
        chunks.append([hashlib.sha256(b[i:i+4096]).digest()for i in range(0,len(b),4096)])
    rng=random.Random(203);roots={}
    for i in range(2048):
        c=chunks[i%len(chunks)];at=rng.randrange(len(c)-15)
        roots[i]=Root(i,1,"current" if i%3 else "history",rng.randrange(-100,1),tuple(set(c[at:at+16])))
    pol=Policy((30,90),(7,45),1);p=Projection(roots,pol,0);assert p.effective()==full(roots,pol,0)
    delta_ns=oracle_ns=0;full_roots=0
    for day in range(1,121):
        start=time.perf_counter_ns();p.advance(day)
        if day%9==0:
            id=day;old=p.roots[id];p.replace(Root(id,old.seq+1,"history",day,old.chunks))
        if day==45:
            # Add an actual overlapping hot root; cold references must never downgrade its pieces.
            old=p.roots[9];p.replace(Root(9000,1,"current",day,old.chunks))
        if day==60:p.remove(9000)
        if day==80:p.policy(Policy((35,100),(14,55),2))
        if day==100:p.advance(day-3) # clock rollback must not leave stale derived projection
        result=p.effective();delta_ns+=time.perf_counter_ns()-start
        start=time.perf_counter_ns();expected=full(p.roots,p.pol,p.now);oracle_ns+=time.perf_counter_ns()-start;full_roots+=len(p.roots)
        assert result==expected
    print("timed1636","actual_source_files",len(chunks),"synthetic_roots",len(roots),"days",120,"full_root_visits",full_roots,"deadline_events",p.events,"effective_chunks",len(p.effective()),"delta_total_ns_retained_projection",delta_ns,"full_total_ns",oracle_ns,"exact",True)
if __name__=="__main__":main()
