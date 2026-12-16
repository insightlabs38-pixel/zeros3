#!/usr/bin/env python3
"""Exact mapping and offset-table accounting; lengths and accesses are modeled."""
from bisect import bisect_right
from itertools import accumulate
import random, statistics

def compact32(prefix):
    out=[]
    for i in range(0,len(prefix),2):
        lo=prefix[i]
        hi=prefix[i+1] if i+1<len(prefix) else 0
        assert hi < 1<<32 and lo < 1<<32
        out.append(lo+ (hi<<32))
    return out

def floor_packed(table,n,off):
    lo,hi=0,n
    while lo<hi:
        mid=(lo+hi)//2
        j=mid+1
        value=(table[j//2]>>(32*(j%2)))&0xffffffff
        if value<=off:lo=mid+1
        else:hi=mid
    return lo

def floor_sparse(checkpoints,lengths,stride,off):
    block=bisect_right(checkpoints,off)-1
    i,position=block*stride,checkpoints[block]
    probes=0
    while i<len(lengths):
        probes+=1
        end=position+lengths[i]
        if end>off:return i,probes
        i+=1
        position=end
    raise AssertionError('offset outside descriptor')

def deterministic(k,n):
    if k=='fixed':return [65536]*n
    if k=='irregular':return [8192+(i*104729)%253953 for i in range(n)]
    if k=='wide':return [262144 if i%11 else 57344 for i in range(n)]
    raise ValueError(k)

print('model only: exact offsets and operation counts, no latency')
print('shape n total dense_B packed32_or_fallback_B stride4_B stride16_B stride64_B mean_scans4,16,64 max_scans4,16,64')
checked=0
for k in ('fixed','irregular','wide'):
    for n in (8,32,768,8192,32768,65536):
        lengths=deterministic(k,n)
        prefix=[0,*accumulate(lengths)]
        total=prefix[-1]
        packed=compact32(prefix) if total<1<<32 else None
        rng=random.Random(8711)
        # Every exact boundary is verified, with adjacent points plus uniform/clustered spans.
        queries=[q for v in prefix for q in (v-1,v,v+1) if 0<=q<total]
        queries += [rng.randrange(total) for _ in range(4096)]
        queries += [max(0,min(total-1,total//2+rng.randrange(-262144,262145))) for _ in range(1024)]
        sizes,means,maxs=[],[],[]
        for stride in (4,16,64):
            table=prefix[::stride]
            probes=[]
            sizes.append(8*len(table))
            for q in queries:
                want=bisect_right(prefix,q)-1
                i,p=floor_sparse(table,lengths,stride,q)
                assert i==want and prefix[i]<=q<prefix[i+1]
                probes.append(p)
            means.append(f'{statistics.mean(probes):.1f}')
            maxs.append(max(probes))
            checked+=len(queries)
        if packed:
            for q in queries:
                assert floor_packed(packed,n,q)==bisect_right(prefix,q)-1
            checked+=len(queries)
        print(k,n,total,len(prefix)*8,len(packed)*8 if packed else len(prefix)*8,*sizes,
              ','.join(means),','.join(map(str,maxs)))
print('exact_queries_checked',checked)
