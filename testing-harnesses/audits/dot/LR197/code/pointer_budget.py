"""Project pointer scratch lower bound for today's reservation path."""
from native_geometry import PAGE, native, merge, pp
from pathlib import Path
from statistics import median
from collections import defaultdict
import random, sys

def waves(reqs, mem, cap, gap):
    mem = set(mem)
    for lo, hi in merge(reqs, gap):
        target = pp(lo,hi)
        new = target-mem
        if not new or len(new) > cap: continue
        yield len(target), len(new)
        cap -= len(new)
        mem.update(new)

def p95(values):
    x=sorted(values)
    return x[max(0,(95*len(x)+99)//100-1)] if x else 0

def main():
    full,spans,universe = native(Path(sys.argv[1]))
    rng=random.Random(36197)
    print("shape residency waves p50_full_pages p95_full_pages old_min_bytes new_min_bytes possible_saving_pct max_saving_one_wave")
    for shape in ("whole-nearby","mixed-cluster","sparse","long-interval"):
        for warm in ("cold","third-resident","nine-tenths-resident"):
            a=defaultdict(int); old=[];new=[]
            mem=() if warm=="cold" else rng.sample(range(universe),universe//3 if warm=="third-resident" else 9*universe//10)
            for i in range(300):
                start=rng.randrange(len(full)-20)
                rs=full[start:start+20]
                if shape=="mixed-cluster":
                    start=rng.randrange(len(spans)-20)
                    rs=[s[rng.randrange(len(s))] for s in spans[start:start+20:4]]
                elif shape=="sparse":
                    rs=[s[rng.randrange(len(s))] for s in rng.sample(spans,16)]
                elif shape=="long-interval":
                    rs=[(rs[0][0],rs[-1][1])]
                for touched,owned in waves(rs,mem,256,16*PAGE):
                    old.append(8*(touched+owned))
                    new.append(8*owned)
                    a[touched]+=1
            size=[k for k,v in a.items() for _ in range(v)]
            pct=(1-sum(new)/sum(old))*100 if old else 0
            print(shape,warm,len(old),median(size) if size else 0,p95(size),sum(old),sum(new),f"{pct:.3f}",max((i-j for i,j in zip(old,new)),default=0))
if __name__=="__main__": main()
