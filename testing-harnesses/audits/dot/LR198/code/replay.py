"""Replay ZeroS3-style CLOCK/admission with distinct lookup weights."""
import random
from hashlib import sha256
from struct import pack
from collections import Counter

def sample(n,shape,ratio,seed):
    r=random.Random(seed)
    for i in range(60000):
        if shape=="uniform" or i%5==0:
            key=r.randrange(n)
        else:
            hot=max(12,n//12)
            key=(r.randrange(hot)+((i//1500)*37 if shape=="drift" else 0))%n
        yield key,r.random()<ratio

def replay(trace,n,cap,weight):
    fp=[int.from_bytes(sha256(pack("<Q",i)).digest()[8:16],"little")|1 for i in range(n)]
    door=[0]*64
    ring=[]
    where={}
    ref=set()
    hand=0
    k=decision=sightings=actual=hits=misses=admits=evict=0
    lh=la=look=actual_look=0
    K=Counter()
    def adapt():
        nonlocal k,decision,lh,la,look
        dh,da=hits-lh,admits-la
        lh,la,look=hits,admits,actual_look if weight.startswith("weighted-ratio") else hits+misses
        old=k
        if da>=16 and dh<2*da and k<6: k+=1
        elif k>0 and dh>=4*da+16: k-=1
        decision+=k!=old
    for key,part in trace:
        K[k]+=1
        hit=key in where
        actual_look+=1
        found_door=door[(fp[key]>>5)%len(door)]==fp[key]
        double_hit=weight in ("duplicate-hit","duplicate-repeated","weighted-ratio","weighted-ratio-repeat")
        double_miss=weight=="duplicate-both" or weight.endswith("repeat") and found_door or weight=="duplicate-repeated" and found_door
        count=2 if part and (double_hit and hit or double_miss and not hit) else 1
        for _ in range(count):
            if hit:hits+=1
            else:misses+=1
            if not weight.startswith("weighted-ratio") and hits+misses>=look+4096:adapt()
        if weight.startswith("weighted-ratio") and actual_look>=look+4096:adapt()
        if hit:
            ref.add(key)
            actual+=1
            continue
        f=fp[key];i=(f>>5)%len(door)
        if door[i]!=f:
            door[i]=f
            continue
        if k:
            sightings+=1
            if sightings&((1<<k)-1):continue
        if len(ring)==cap:
            while True:
                hand%=len(ring)
                v=ring[hand]
                if v in ref:
                    ref.remove(v);hand+=1
                    continue
                end=ring.pop()
                if hand<len(ring):
                    ring[hand]=end;where[end]=hand
                del where[v];evict+=1
                break
        where[key]=len(ring)
        ring.append(key)
        admits+=1
        if admits-la>=32:adapt()
    return actual,hits,misses,admits,evict,decision,round(sum(a*b for a,b in K.items())/max(1,sum(K.values())),3)

def main():
    print("keys cap shape partial policy actualHits countedHits countedMiss admits evictions throttleChanges meanThrottle")
    for n in (192,1536):
        for cap in (32,96):
            for shape in ("uniform","mixed","drift"):
                for q in (0.25,0.90):
                    tr=list(sample(n,shape,q,198365))
                    for w in ("one","duplicate-hit","duplicate-both","weighted-ratio","duplicate-repeated","one-hit-repeat","weighted-ratio-repeat"):
                        print(n,cap,shape,q,w,*replay(tr,n,cap,w))
    t=list(sample(192,"mixed",0,198365))
    assert replay(t,192,32,"one")==replay(t,192,32,"duplicate-hit")==replay(t,192,32,"duplicate-both")==replay(t,192,32,"weighted-ratio")
if __name__=="__main__": main()
