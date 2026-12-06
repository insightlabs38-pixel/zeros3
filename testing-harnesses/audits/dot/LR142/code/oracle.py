#!/usr/bin/env python3
"""Cold, no-hole model. Not the native cache, no code copied from WaRP."""
from itertools import combinations
from random import Random
from statistics import median

PAGE=16384
def cost(span,rtt,bps):
    return rtt+(span*PAGE*1_000_000+bps-1)//bps

def score(plan,p,rtt,bps):
    ts=[cost(b-a,rtt,bps) for a,b in plan]
    # Integer P times the continuous Graham bound surrogate.
    return sum(ts)+(p-1)*max(ts)

def enumerate_best(rows,p,k,rtt,bps):
    best=None
    for n in range(1,min(k,len(rows))+1):
        for cuts in combinations(range(1,len(rows)),n-1):
            plan=[(rows[a][0],rows[b-1][1])
                  for a,b in zip((0,)+cuts,cuts+(len(rows),))]
            z=score(plan,p,rtt,bps)
            best=z if best is None else min(z,best)
    return best

def cap_dp(rows,p,k,rtt,bps):
    n=len(rows)
    if n==0:return (0,[])
    c=[[cost(rows[j][1]-rows[i][0],rtt,bps) for j in range(i,n)]
       for i in range(n)]
    best=None,None
    for cap in sorted({v for row in c for v in row}):
        old={0:(0,[])}
        for _ in range(min(k,n)):
            new={}
            for start,(w,plan) in old.items():
                for end,v in enumerate(c[start],start+1) if start<n else ():
                    if v>cap:break
                    if end not in new or w+v<new[end][0]:
                        new[end]=w+v,plan+[(rows[start][0],rows[end-1][1])]
            if n in new:
                w,plan=new[n]
                z=score(plan,p,rtt,bps)
                if best[0] is None or z<best[0]:best=z,plan
            old=new
    return best

def greedy(rows,gap,cap=None):
    plan=[]
    for a,b in rows:
        if plan and a<=plan[-1][1]+gap and (cap is None or b-plan[-1][0]<=cap):
            plan[-1]=plan[-1][0],b
        else:plan.append((a,b))
    return plan

def main():
    assert greedy([(0,1),(4,5),(8,9)],3)==[(0,9)]
    rg=Random(142)
    lines=[]
    for i in range(120):
        n=rg.randrange(4,13); pos=0; rows=[]
        for _ in range(n):
            w=rg.randrange(1,5); rows.append((pos,pos+w));pos+=w+rg.randrange(0,32)
        for p in (1,2,8):
            rtt,bps=((4000,250_000_000),(12000,12_000_000))[i%2]
            gap=max(1,rtt*bps//(4*PAGE*1000000))
            controls=[greedy(rows,gap),greedy(rows,gap,32),list(rows)]
            for k in sorted(set((3,n))):
                z,best=cap_dp(rows,p,k,rtt,bps)
                assert z==enumerate_best(rows,p,k,rtt,bps) and len(best)<=k, (i,p,k)
                for a,b in rows:assert any(x<=a and b<=y for x,y in best)
                if k==n:
                    line=[score(pi,p,rtt,bps)/z for pi in controls]
                    assert min(line)>=1.0
                    lines.append((p,line))
    print("exact partition cross-checks",120*3*2)
    for p in (1,2,8):
        m=[v for q,v in lines if q==p]
        print("parallelism",p,"median ratios stock, cap, separate",*(round(median(z),4) for z in zip(*m)))
if __name__=="__main__":main()
