#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
import csv,statistics,sys

packs={}; spans=defaultdict(dict)
for arg in sys.argv[1:]:
    for ln in Path(arg).read_text().splitlines():
        k,*f=ln.split('\t')
        if k=='PACK76':
            key=tuple(f[:8])
            if key in packs: raise ValueError(('duplicate pack',key))
            s,m,t,c,selected,b=f[8:]
            packs[key]=(int(s),int(m),int(t),int(c),selected,int(b))
        if k=='SPAN76' and len(f)==16:
            key=tuple(f[:8]);w,p,*rest=f[8:]
            if (w,p) in spans[key]:raise ValueError(('duplicate span',key,w,p))
            spans[key][w,p]=tuple(map(int,rest))

complete={k for k in packs if len(spans[k])==6}
for k in sorted(packs.keys()-complete):
    print('UNVERIFIED',*k,file=sys.stderr)

d=defaultdict(list)
for k in complete:
    if k[:-1]+('identity',) not in complete: continue
    cohort,name,window,off,tile,unit,codec,mode=k
    if mode=='identity':continue
    d[cohort,name,window,tile,unit,codec,mode].append(k)
    d[cohort,'ALL',window,tile,unit,codec,mode].append(k)

def ratio(a,b):return f'{sum(a)/sum(b):.6f}'
w=csv.writer(sys.stdout,delimiter='\t',lineterminator='\n')
w.writerow(('cohort','source','window','tile','unit','native','mode','pack_pairs','storage_ratio','win_count','largest_pack_loss','map_bytes','median_cpu_ratio','total_attempts','selected_nonid','4K_random_ops_ratio','4K_random_bytes_ratio','64K_random_ops_ratio','64K_random_bytes_ratio','64K_aligned_ops_ratio','64K_aligned_bytes_ratio','64K_hot_ops_ratio','64K_hot_bytes_ratio'))
for h,v in sorted(d.items()):
    bb=[k[:-1]+('identity',) for k in v]
    aa=list(map(packs.get,v));base=list(map(packs.get,bb))
    vals=[]
    for wsize,pattern in [('4096','random'),('65536','random'),('65536','aligned'),('65536','hot')]:
        z=wsize,pattern
        for j in [1,2]:vals.append(ratio([spans[k][z][j] for k in v],[spans[k][z][j] for k in bb]))
    w.writerow((*h,len(v),ratio([a[0] for a in aa],[b[0] for b in base]),sum(a[0]<b[0] for a,b in zip(aa,base)),f'{max(a[0]/b[0] for a,b in zip(aa,base)):.6f}',sum(a[1] for a in aa),f'{statistics.median(a[2]/b[2] for a,b in zip(aa,base)):.4f}',sum(a[3] for a in aa),sum(a[4]!='identity' and a[1]>0 for a in aa),*vals))
print(f'verified records {len(complete)} of {len(packs)}; verified logical range reads {sum(sum(a[0] for a in spans[k].values()) for k in complete)}',file=sys.stderr)
