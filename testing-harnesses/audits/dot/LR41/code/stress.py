"""Held-out synthetic variables and phase drift, separate from exact-fit tape values."""
import collections as c,csv,random,statistics as s,sys
from drift import forecast_replay,perturb
from replay import replay

def workload(seed,shape):
    r=random.Random(seed);keys=list(range(48));hot=keys[:8];mid=keys[8:24];cold=keys[24:]
    sz={k:r.choice((1,2,4,8,16,32)) for k in keys}
    costs={k:r.choice((1,3,8,21,55,144)) for k in keys}
    if shape=="heavy-hot":
        for k in hot:sz[k]=r.choice((16,32));costs[k]=r.choice((55,144))
        tape=[r.choice(hot if r.randrange(10)<7 else keys) for _ in range(216)]
    elif shape=="cold-cost-spike":
        for k in cold:costs[k]=144
        tape=[]
        for j in range(9):tape.extend([r.choice(hot+mid) for _ in range(20)]+cold[j:j+4])
    elif shape=="phase-reversal":
        tape=[r.choice(hot) for _ in range(72)]+[r.choice(mid) for _ in range(72)]+[r.choice(cold) for _ in range(72)]
        for k in mid:costs[k]=r.choice((21,55,144))
    elif shape=="rare-revisit":
        tape=[r.choice(keys) for _ in range(208)]
        tape[115:123]=hot;tape[-8:]=hot
    elif shape=="cyclic-size-skew":
        tape=(keys[:24]+list(reversed(keys[6:22]))+hot)*5
    else:raise ValueError(shape)
    seedmem={};capacity=120;used=0
    prior=list(keys);r.shuffle(prior)
    for k in prior:
        if r.random()<=.5 and used+sz[k]<=capacity:
            seedmem[k]=sz[k];used+=sz[k]
    return tape,seedmem,sz,costs,capacity

variants=("stock-no-advice","strict-future","lag64-future","unguarded-future")
roll=c.defaultdict(list)
for shape in ("heavy-hot","cold-cost-spike","phase-reversal","rare-revisit","cyclic-size-skew"):
    for j in range(40):
        t,sd,sz,w,cap=workload(j+8201,shape)
        lr=replay(t,sd,sz,w,cap,"lru")[0]
        for case in ("perfect","batch8","drops5","phase-shift"):
            if case=="perfect":pred=t
            elif case=="batch8":pred=perturb(t,j,8,0)
            elif case=="drops5":pred=perturb(t,j,8,5)
            else:
                p=len(t)//3;pred=t[p:]+t[:p]
            for v in variants:
                if v==variants[0]:cost,drop=lr,0
                else:
                    metrics=forecast_replay(t,pred,sd,sz,w,cap,"future",v!="unguarded-future",64 if v=="lag64-future" else None)
                    cost,drop=metrics[0],metrics[-1]
                roll[shape,case,v].append((cost/lr,drop))
o=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
o.writerow(("shape","forecast","mode","seeds","median_weighted_ratio","worst_ratio","best_ratio","strict_regressions","fallbacks"))
for k,values in roll.items():
    r=[x for x,_ in values]
    o.writerow((*k,len(r),round(s.median(r),5),round(max(r),5),round(min(r),5),sum(x>1 for x in r),sum(y>0 for _,y in values)))
