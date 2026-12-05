"""LR41 independent variable-size residency policies and exact fractional interval bound."""
import argparse, bisect, collections as c, csv, heapq, random, statistics as stat, sys
from fractions import Fraction as F
from functools import lru_cache
from pathlib import Path

def read_tape(path):
    ev=[(a,k,int(n)) for a,k,n in (r.split() for r in Path(path).read_text().splitlines())]
    assert ev[0][0]=="Q"
    seed=c.OrderedDict((k,n) for a,k,n in ev if a=="I")
    sz={k:n for a,k,n in ev if a in "IBH"}
    trace=[k for a,k,n in ev if a in "MHJ"]
    # Independent stock asynchronous operation check, not the offline replay.
    resident=c.OrderedDict(seed)
    active=set(); result=c.Counter(); built=0
    for a,k,n in ev[1:]:
        if a=="I":continue
        result[a]+=1
        if a=="M":
            assert k not in resident and k not in active
            active.add(k)
        elif a=="H":
            assert resident[k]==n
            resident.move_to_end(k)
        elif a=="J": assert k in active
        elif a=="B":
            active.remove(k);built+=n
            if n<=ev[0][2]:resident[k]=n
        elif a=="E":
            assert k==next(iter(resident)) and resident[k]==n
            del resident[k]
        elif a=="U": assert n>1
        else:raise ValueError(a)
    assert not active and result["M"]==result["B"]
    assert all(k in sz for k in trace)
    return ev[0][2],seed,sz,trace,(result,built)

def intervals(trace,seed,sz,w):
    last={k:0 for k in seed}
    # Zero-duration edges occur only for an initially resident first request.
    just=0; I=[]
    for i,k in enumerate(trace):
        if k in last:
            if last[k]==i:
                assert i==0 and k in seed
                just+=w[k]
            else:I.append((last[k],i,sz[k],w[k],k))
        last[k]=i
    return just,I

def fractional(trace,seed,sz,w,budget):
    """Upper bound on saved objective: send B units from time 0 to T.
    Using interval edge i->j may consume at most size bytes, gains weight/size each.
    Fractional loads relax rather than round the physical integral choices.
    """
    free,I=intervals(trace,seed,sz,w)
    T=len(trace)
    if not T or not budget:return F(free),0,0
    adj=[[] for _ in range(T+1)]
    ix=[]
    def edge(a,b,cap,cost):
        x=[b,len(adj[b]),cap,cost]
        y=[a,len(adj[a]),0,-cost]
        adj[a].append(x);adj[b].append(y)
        return x
    for t in range(T):edge(t,t+1,budget,F(0))
    for a,b,n,gain,k in I:
        if n>budget:continue
        ix.append((edge(a,b,n,-F(gain,n)),n))
    # Initial shortest path potentials via forward-only DAG; reverse edges empty.
    h=[None]*(T+1);h[0]=F(0)
    for u in range(T):
        for v,_,cap,co in adj[u]:
            if not cap:continue
            d=h[u]+co
            if h[v] is None or d<h[v]:h[v]=d
    sent=0; cost=F(0); steps=0
    while sent<budget:
        d=[None]*(T+1);prev=[None]*(T+1)
        d[0]=F(0);q=[(F(0),0)]
        while q:
            x,u=heapq.heappop(q)
            if d[u]!=x:continue
            for j,(v,_,cap,co) in enumerate(adj[u]):
                if not cap:continue
                z=co+h[u]-h[v]
                assert z>=0,(u,v,z)
                nd=x+z
                if d[v] is None or nd<d[v]:
                    d[v]=nd;prev[v]=(u,j);heapq.heappush(q,(nd,v))
        assert d[T] is not None
        for u in range(T+1):
            if d[u] is not None:h[u]+=d[u]
        n=budget-sent;u=T
        while u:
            a,j=prev[u]
            n=min(n,adj[a][j][2]);u=a
        u=T
        while u:
            a,j=prev[u];v,rev,_,co=adj[a][j]
            assert v==u
            adj[a][j][2]-=n;adj[u][rev][2]+=n
            cost+=n*co;u=a
        sent+=n;steps+=1
    fractional_edges=sum(0<edge[2]<orig for edge,orig in ix)
    return free-cost,steps,fractional_edges

def exact_dp(tape,seed,sz,w,budget):
    """Enumerate reachable resident subsets for a small tape, allowing bypass."""
    keys=list(sz);i={k:j for j,k in enumerate(keys)}
    n=len(keys);assert n<=12
    szs=[sz[k] for k in keys];C={}
    for mask in range(1<<n):
        s=sum(szs[j] for j in range(n) if mask>>j&1)
        if s<=budget:C[mask]=s
    @lru_cache(None)
    def sub(mask):
        valid=[]
        x=mask
        while True:
            if x in C:valid.append(x)
            if not x:break
            x=(x-1)&mask
        return valid
    states={sum(1<<i[k] for k in seed):0}
    for key in tape:
        b=1<<i[key]; nxt={}
        for mask,cost in states.items():
            v=cost+(0 if b&mask else w[key])
            for act in sub(mask|b):
                if act not in nxt or v<nxt[act]:nxt[act]=v
        states=nxt
    return min(states.values())

def interval_greedy(tape,seed,sz,w,budget,order):
    F0,I=intervals(tape,seed,sz,w)
    if order=="density":
        arrange=lambda x:(F(x[3],x[2]*max(1,x[1]-x[0])),x[3],-x[1],x[4])
    elif order=="benefit":
        arrange=lambda x:(x[3],F(x[3],x[2]),-x[1],x[4])
    else:raise ValueError(order)
    caps=[budget]*len(tape)
    saved=F0; hits=int(bool(tape and tape[0] in seed)); missedB=sum(sz[k] for k in tape)-(sz[tape[0]] if hits else 0)
    for a,b,n,wgt,k in sorted(I,key=arrange,reverse=True):
        if min(caps[a:b])>=n:
            for k_ in range(a,b):caps[k_]-=n
            saved+=wgt;hits+=1;missedB-=n
    return sum(w[k] for k in tape)-saved,len(tape)-hits,missedB,budget-min(caps,default=budget),0

def replay(tape,seed,sz,w,budget,policy,horizon=128):
    mem=c.OrderedDict(seed);used=sum(mem.values());peak=used
    due=c.defaultdict(c.deque);freq=c.Counter();scores={k:0.0 for k in seed}
    H=0.0; missed=buildB=cost=evictions=0
    for pos,key in enumerate(tape):due[key].append(pos)
    for pos,key in enumerate(tape):
        q=due[key];assert q.popleft()==pos
        freq[key]=min(3,freq[key]+1) if policy=="fifo-2" else freq[key]+1
        if key in mem:
            if policy in ("lru","gds"):mem.move_to_end(key)
            if policy=="gds":scores[key]=H+w[key]*freq[key]/sz[key]
            continue
        n=sz[key];missed+=1;buildB+=n;cost+=w[key]
        if n>budget:continue
        def nd(k):
            if due[k] and due[k][0]-pos<=horizon:return due[k][0]-pos
            return None
        def priority(k):
            di=nd(k)
            if di is None:return (0,0,k)
            if policy=="future":return (1,1/di,k)
            if policy=="value":return (1,w[k]/(sz[k]*di),k)
            if policy=="value2":
                n2=sum(1 for j in due[k] if j-pos<=horizon)
                return (1,w[k]*min(3,n2)/(sz[k]*di),k)
            raise ValueError(policy)
        if policy.startswith("value") or policy=="future":
            p=priority(key)
            if not p[0]:continue
            victims=[]
            x=used
            for old in sorted(mem,key=priority):
                if x+n<=budget:break
                if priority(old)>p:break
                x-=mem[old];victims.append(old)
            if x+n>budget:continue
            for old in victims:used-=mem.pop(old);evictions+=1
        else:
            while used+n>budget:
                if policy=="gds":
                    old=min(mem,key=lambda z:(scores[z],z))
                    H=scores.pop(old)
                else:
                    old=next(iter(mem))
                    if policy=="fifo-2" and freq[old]>1:
                        freq[old]-=1;mem.move_to_end(old);continue
                used-=mem.pop(old);evictions+=1
        mem[key]=n;used+=n
        assert used<=budget
        peak=max(peak,used)
        if policy=="gds":scores[key]=H+w[key]*freq[key]/n
    return cost,missed,buildB,peak,evictions

def controls(count):
    rng=random.Random(410431)
    gap=[]; unequal=eq=0
    for j in range(count):
        k=rng.randrange(2,8);keys=list(map(str,range(k)))
        same=j%4==0
        sz={x:(1 if same else rng.randrange(1,9)) for x in keys}
        cap=rng.randrange(1,max(sz.values())*3+2)
        order=list(keys);rng.shuffle(order);used=0;seed={}
        for key in order:
            if rng.randrange(2) and used+sz[key]<=cap:
                seed[key]=sz[key];used+=sz[key]
        tape=[rng.choice(keys) for _ in range(rng.randrange(1,17))]
        w={x:rng.randrange(1,51) for x in keys}
        total=sum(w[t] for t in tape)
        exact=exact_dp(tape,seed,sz,w,cap)
        frac,_,edges=fractional(tape,seed,sz,w,cap)
        assert F(total)-frac<=exact,(j,tape,seed,sz,w,cap,frac,exact)
        if same:
            assert frac==total-exact
            eq+=1
        else:
            unequal+=1
        gap.append(float(F(exact)-F(total)+frac))
        for policy in ("lru","gds","fifo-2","future","value","value2"):
            got,*_=replay(tape,seed,sz,w,cap,policy,8)
            assert got>=exact,(j,policy,got,exact)
        for policy in ("density","benefit"):
            got,*_=interval_greedy(tape,seed,sz,w,cap,policy)
            assert got>=exact,(j,policy,got,exact)
    print(f"exact_controls={count} equal_size_exact={eq} unequal_size={unequal} fractional_gap_positive={sum(x>0 for x in gap)} max_gap={max(gap):.6f}")

def main():
    ap=argparse.ArgumentParser()
    ap.add_argument("--controls",type=int)
    ap.add_argument("--objectives",default="count,bytes")
    ap.add_argument("traces",nargs="*")
    a=ap.parse_args()
    if a.controls:
        controls(a.controls);return
    o=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
    o.writerow(("family","objective","capacity","requests","union","policy","horizon","cost","misses","build_B","peak_B","evictions","flow_steps","fractional_edges"))
    for path in a.traces:
        f=Path(path).stem.removeprefix("index-")
        b,seed,sz,tape,(obs,B)=read_tape(path)
        for objective in a.objectives.split(","):
            w={k:1 if objective=="count" else n for k,n in sz.items()}
            assert objective in ("count","bytes")
            total=sum(w[k] for k in tape)
            measured=obs["B"] if objective=="count" else B
            o.writerow((f,objective,b,len(tape),obs["U"],"observed-async",0,measured,obs["B"],B,b,obs["E"],0,0))
            for cap in (b,b+b//2,2*b):
                for p in ("lru","gds","fifo-2"):
                    o.writerow((f,objective,cap,len(tape),obs["U"],p,0,*replay(tape,seed,sz,w,cap,p),0,0))
                for h in (32,128,len(tape)+1):
                    for p in ("future","value","value2"):
                        o.writerow((f,objective,cap,len(tape),obs["U"],p,h,*replay(tape,seed,sz,w,cap,p,h),0,0))
                if cap==b:
                    for p in ("density","benefit"):
                        o.writerow((f,objective,cap,len(tape),obs["U"],"interval-"+p,len(tape)+1,*interval_greedy(tape,seed,sz,w,cap,p),0,0))
                    best,j,r=fractional(tape,seed,sz,w,cap)
                    o.writerow((f,objective,cap,len(tape),obs["U"],"fractional-bound",len(tape)+1,f"{float(total-best):.6f}","","",cap,"",j,r))
if __name__=="__main__":main()
