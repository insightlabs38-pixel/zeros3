"""A synthetic capacity/lifecycle screen. No engine mutations or elapsed-time claim."""
from math import exp, ceil
from statistics import median

def stock(n):
    need=max(1,(n*10+255)//256)
    step=1<<max(0,need.bit_length()-4)
    return (need+step-1)//step*step

def baseline(ns): return [stock(n) for n in ns]

def front(ns):
    a,b=(18*ns[0]+255)//256,(13*ns[1]+255)//256
    return [a,b,sum(baseline(ns))-a-b]

def fpr(n,blocks):
    lam=n/blocks
    p=exp(-lam)
    s=0.0
    for k in range(1,max(160,ceil(lam*3))+1):
        p*=lam/k
        s+=p*(1-(31/32)**k)**8
    return s

for base in (2**17,2**20):
    init=[base//64,base//8,base]
    for shape, schedule in {
        "front": [0]*40, "middle":[1]*40, "large":[2]*40,
        "alternating":[0,1,2,1,0]*8,
    }.items():
        for policy in ("uniform","front-fixed-budget","envelope-2pct"):
            counts=init[:]
            initial=baseline(init) if policy=="uniform" else front(init)
            current=initial[:]
            changes=[0,0,0]
            planned_rows=adjusted=0
            ratio,approx=[],[]
            for i in schedule:
                counts[i]+=max(1,counts[i]//100)
                cap=sum(baseline(counts))
                if policy=="uniform":
                    nxt=baseline(counts)
                elif policy=="front-fixed-budget":
                    nxt=front(counts)
                else:
                    nxt=current[:]
                    for j,n in enumerate(counts):
                        wanted=ceil(n*initial[j]/init[j])
                        if wanted*8>current[j]*9:
                            nxt[j]=ceil(wanted*1.04)
                    if sum(nxt)*100>cap*102:
                        nxt=front(counts)
                        adjusted+=1
                for j,(a,b) in enumerate(zip(current,nxt)):
                    if a!=b:
                        changes[j]+=1
                        planned_rows+=counts[j]
                current=nxt
                ratio.append(sum(nxt)/cap)
                approx.append(sum(fpr(n,b) for n,b in zip(counts,nxt)))
            print(f"LR130ENV n={base} shape={shape} mode={policy} changes={','.join(map(str,changes))} scans={planned_rows} "
                  f"rebalance={adjusted} max_memory={max(ratio):.6f} median_fpp_sum={median(approx):.6f}")
