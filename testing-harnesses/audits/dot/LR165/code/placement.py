#!/usr/bin/env python3
"""Physical block-accounting model, not a throughput or crash simulator."""
import csv,itertools,math,random,sys
from collections import defaultdict
P=4096;FRAME=64;PACK=128
def roundpage(n):return ((n+P-1)//P)*P
def sizepack(xs):return roundpage(PACK+sum(n+FRAME for n,*_ in xs)) if xs else 0

def make_panel(n,case,seed):
    r=random.Random(3869+seed+case*149)
    widths=[56*1024,70*1024,100*1024,136*1024,176*1024]
    xs=[]
    for i in range(n):
        s=widths[(i//6)%5]+r.randint(-200,800)
        if case==0:
            survivor=r.random()<.2; signal=r.random()<.2
        elif case==1:
            survivor=(i*5)//n>=4;signal=(i*10)//n>=8
        elif case==2:
            survivor=i%5==0;signal=survivor
        elif case==3:
            survivor=(i%17 in (0,1,2,3)) or i%53==0
            signal=survivor
            if r.random()<.18:signal=not signal
        else:
            survivor=r.random() < (.52 if s<100*1024 else .11)
            signal=r.random() < (.52 if s<100*1024 else .11)
        xs.append((s,survivor,signal))
    return xs

def simulate(xs,threshold,group,policy):
    pending={};done=[];loose=[]
    for x in xs:
        n,live,tag=x
        if n>threshold:loose.append(x);continue
        cohort=0 if policy=="arrival" else (live if policy=="oracle" else tag)
        groupx=pending.setdefault(cohort,[]);groupx.append(x)
        if len(groupx)==group:done.append(groupx);pending[cohort]=[]
    done.extend(v for v in pending.values() if v)
    live_loose=[x for x in loose if x[1]]
    init=sum(map(sizepack,done))+sum(roundpage(x[0]) for x in loose)
    physical_gc=sum(roundpage(x[0]) for x in live_loose)
    physical_rep=physical_gc;rewritten=0;held=0;repack_n=0
    for g in done:
        live=[x for x in g if x[1]]
        if not live:continue
        a=sizepack(g);b=sizepack(live)
        physical_gc+=a;held+=a-b
        if sum(x[0] for x in live) * 5 < sum(x[0] for x in g) * 3:
            physical_rep+=b;rewritten+=b;repack_n+=1
        else:physical_rep+=a
    return (len(loose)+len(done),sum(x[0] for x in xs if x[1]),init,physical_gc,physical_rep,rewritten,held,repack_n)

if __name__=="__main__":
    write=csv.writer(sys.stdout)
    write.writerow(["n","scenario","seed","threshold","group","policy","files","live_logical","initial","after_gc","after_optional_repack","repack_writes","held_dead_bytes","packs_rewritten"])
    for n,case,seed,threshold,group,p in itertools.product((30,3072),range(5),(11,23,51),(65536,196608),(8,32),("arrival","tag","oracle")):
        xs=make_panel(n,case,seed)
        args=simulate(xs,threshold,group,p)
        assert args[3]>=args[1] and args[4]>=args[1] and args[2]>=args[3]>=args[4]
        write.writerow((n,case,seed,threshold,group,p,*args))
