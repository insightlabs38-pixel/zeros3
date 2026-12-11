"""Restricted contiguous interval frontier; no remote I/O or fixture trust."""
import sys
from itertools import combinations

def normalize(intervals):
    merged = []
    for lo, hi in sorted(intervals):
        if not 0 <= lo < hi:
            raise ValueError("invalid interval")
        if merged and lo <= merged[-1][1]:
            merged[-1] = (merged[-1][0], max(hi, merged[-1][1]))
        else:
            merged.append((lo, hi))
    return merged

def frontier(intervals, part, maxgap):
    """Allowed merge boundaries coincide with observed warm-span ends."""
    g = normalize(intervals)
    if len(g)>128 or not g or part<=0 or maxgap<0:
        raise ValueError("outside bounded experiment")
    dp = [{0:0}] + [{} for _ in g]
    for i, (lo, _) in enumerate(g):
        for j in range(i,len(g)):
            if j>i and g[j][0]-g[j-1][1]>maxgap:
                break
            wire = g[j][1]-lo
            requests = (wire+part-1)//part
            for k, n in dp[i].items():
                nxt=dp[j+1];key=k+requests;cost=n+wire
                nxt[key]=min(cost,nxt.get(key,cost))
    best = float("inf")
    out=[]
    for k,v in sorted(dp[-1].items()):
        if v<best:out.append((k,v));best=v
    return out

def brute(g,part,maxgap):
    g=normalize(g); best={}
    for cuts in range(len(g)):
        for cut in combinations(range(1,len(g)),cuts):
            cost=requests=0;ok=True
            p=0
            for q in (*cut,len(g)):
                ok=ok and all(g[i][0]-g[i-1][1]<=maxgap for i in range(p+1,q))
                span=g[q-1][1]-g[p][0];cost+=span;requests+=(span+part-1)//part;p=q
            if ok:best[requests]=min(cost,best.get(requests,cost))
    return [(k,n) for k,n in sorted(best.items()) if all(n<v for x,v in best.items() if x<k)]

if __name__=="__main__":
    import random
    r=random.Random(449)
    for _ in range(400):
        pos=sorted(r.sample(range(1,500),2*r.randrange(1,9)))
        g=list(zip(pos[::2],pos[1::2]));p=r.randrange(8,128);m=r.randrange(100)
        assert frontier(g,p,m)==brute(g,p,m),(g,p,m)
    n=0
    for line in open(sys.argv[1]):
        if "ma1202_geometry " not in line:continue
        fs=dict(x.split("=",1) for x in line.split()[1:]); part=int(fs["piece"]);size=int(fs["size"])
        spans=[tuple(map(int,x.split(":"))) for x in fs["windows"].split(",") if x]
        assert all(b<=size for _,b in spans)
        print(f"case={n} size={size} piece={part} disjoint={len(normalize(spans))}",*(f"gap{gap}={frontier(spans,part,gap)}" for gap in (0,16<<10,64<<10,256<<10)))
        n+=1
    assert n>0
