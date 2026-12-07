#!/usr/bin/env python3
import csv, math,random,sys
from itertools import product
from placement import simulate

out=csv.writer(sys.stdout)
out.writerow(["n","pattern","seed","threshold","group","signal_error","policy","files","live_logical","initial","after_gc","after_optional_repack","repack_writes","held_dead_bytes","packs_rewritten"])
for n,pattern,seed in product((257,4096),range(3),(173,509)):
    for errors in (0,.1,.25,.4):
        r=random.Random(seed+791+43*pattern)
        v=[]
        for i in range(n):
            width=min(240*1024,max(20*1024,round(r.lognormvariate(math.log(88*1024),.48))))
            temp=i//16
            if pattern==0: live=r.random()<(.65 if temp%6==0 else .08)
            elif pattern==1:live=(temp//6)%4 == 0
            else: live=r.random() < (.31 if width>=128*1024 else .12)
            tag=(not live) if r.random()<errors else live
            v.append((width,live,tag))
        for threshold,g,mode in product((65536,196608),(8,32),("arrival","tag","oracle")):
            s=simulate(v,threshold,g,mode)
            assert s[3]>=s[1] and s[4]>=s[1] and s[2]>=s[3]>=s[4]
            out.writerow((n,pattern,seed,threshold,g,errors,mode,*s))
