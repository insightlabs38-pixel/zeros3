"""Window-discovery model. A hit denotes at least one qualifying verified run."""
from itertools import combinations
from statistics import mean

def policies(w, mask):
    chosen = lambda i: (mask >> i) & 1
    all_windows=set(range(w))
    first=[0,1]
    ends=set(range(w)) if any(chosen(i) for i in first) else set(first+[w-1])
    stripe=list((0, (w-1)//2, w-1))
    wide=set(range(w)) if any(chosen(i) for i in stripe) else set(stripe)
    quarter=list((0, w//4, (3*w)//4))
    off=set(range(w)) if any(chosen(i) for i in quarter) else set(quarter)
    return (all_windows,ends,wide,off)

def patterns(w):
    yield 'uniform',list(range(1<<w))
    yield 'one-band', [sum(1<<i for i in range(j,j+k)) for k in range(1,w+1) for j in range(w-k+1)]
    yield 'single-window',[1<<i for i in range(w)]
    yield 'two-islands',[2**a+2**b for a,b in combinations(range(w),2) if b>a+1]
    yield 'none',[0]

for w in (8,16):
    for name,masks in patterns(w):
        print('windows',w,'geometry',name,'masks',len(masks))
        for a,label in enumerate(('full','ends','stripes','offset')):
            visited=[]; hits=[]; missed_pages=0; targets=0
            for mask in masks:
                visit=policies(w,mask)[a]; seen=sum((mask>>i)&1 for i in visit)
                assert seen<=mask.bit_count()
                visited.append(len(visit));hits.append(seen);targets+=mask.bit_count()
                missed_pages+=int(mask!=0 and seen==0)
            fraction=sum(hits)/targets if targets else 1
            print(f'{label:7s} mean_probes={mean(visited):6.3f} eligible_windows_covered={fraction:7.3%} missed_pages={missed_pages}')
