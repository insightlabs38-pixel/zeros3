"""Shadow dictionary-cache traces with fixed 64 resident contexts."""
from collections import OrderedDict
from collections import defaultdict
import random
import statistics

CAP, GHOST, COUNTERS = 64, 128, 512
LOW, HIGH = 41784 + 16384, 159928 + 16384  # LR505 verified file-layer weight
POLICIES = ('fifo','lru','sieve','second-fifo','second-lru','freq','cost-freq')

def cost(k):
    # Interleave validated cost brackets; not a disk time model.
    return HIGH if k % 4 == 0 else LOW

def trace(shape, seed):
    r = random.Random(seed)
    hot = list(range(16))
    out = hot * 8
    hotRank = list(range(16,0,-1))
    for j in range(12000):
        if shape == 'cycle-65':
            out.append(j%65)
        elif shape == 'scan':
            out.append(1000+j if j%4 != 3 else r.choices(hot,weights=hotRank,k=1)[0])
        elif shape == 'mixed-cost':
            # Cost-heavy reusable contexts at ranks 0..7 and many cheap single touches.
            repeat = r.randrange(100) < 40
            out.append(4*r.randrange(8) if repeat else 1001+4*j)
        elif shape == 'cost-inverted':
            # Most repeat hits are cheap contexts, but expensive contexts also recur.
            out.append(4*r.randrange(24)+1 if j%6!=0 else 4*(100+j%73))
        elif shape == 'warm-fitting':
            out.append(r.randrange(24))
        elif shape == 'shift':
            if j%2000==0:hot = [j//2000*100+i for i in range(16)]
            out.append(100000+j if j%3==0 else r.choices(hot,weights=hotRank,k=1)[0])
        elif shape == 'two-pass':
            # Every distinct context returns eventually; within one batch there is little reuse.
            out.append((j%192))
        elif shape == 'ordinary':
            out.append(r.choices(range(96),weights=[1/(i+1) for i in range(96)],k=1)[0])
        else:
            raise ValueError(shape)
    return out

def simulate(keys,policy):
    active = OrderedDict()
    ghost = OrderedDict()
    cnt = OrderedDict()
    # SIEVE keeps insertion order; this models its circular hand over older-to-newer
    # entries, clearing visit flags. No wall-time or host locking claim.
    ring,flags=[],{}
    hand=0
    misses=layout_bytes=0
    phases=[0]*6
    for j,k in enumerate(keys):
        if policy in ('freq','cost-freq'):
            if j%512==0:
                for x in list(cnt):
                    cnt[x]//=2
                    if cnt[x]==0: del cnt[x]
            if k not in cnt and len(cnt)==COUNTERS:cnt.popitem(last=False)
            cnt[k]=cnt.get(k,0)+1
        hit=k in (flags if policy=='sieve' else active)
        if hit:
            if policy=='sieve': flags[k]=True
            elif policy in ('lru','second-lru','freq','cost-freq'): active.move_to_end(k)
            continue
        misses+=1
        layout_bytes+=cost(k)
        if j>=128:
            phases[(j-128)//2000]+=cost(k)
        if policy=='sieve':
            if len(ring)==CAP:
                while True:
                    hand%=len(ring)
                    x=ring[hand]
                    if not flags[x]:
                        ring.pop(hand)
                        del flags[x]
                        break
                    flags[x]=False
                    hand+=1
            ring.append(k);flags[k]=False
            continue
        if policy in ('second-fifo','second-lru'):
            found=k in ghost
            if found:del ghost[k]
            else:
                if len(ghost)==GHOST:ghost.popitem(last=False)
                ghost[k]=True
                continue
        if policy in ('freq','cost-freq') and len(active)==CAP:
            victim=next(iter(active))
            score=lambda x: cnt.get(x,0)*(cost(x) if policy=='cost-freq' else 1)
            if cnt[k]<2 or score(k)<=score(victim):continue
        if len(active)==CAP:active.popitem(last=False)
        active[k]=True
    return misses,layout_bytes,phases

def main():
    for shape in ('ordinary','scan','mixed-cost','cycle-65','two-pass','shift','cost-inverted','warm-fitting'):
        grouped=defaultdict(list)
        for seed in range(12):
            t=trace(shape,1701+seed)
            ref=simulate(t,'fifo')
            for p in POLICIES:
                miss,b,ph=simulate(t,p)
                grouped[p].append((miss,b, b/ref[1],ph[1]/max(1,ref[2][1]),ph[-1]/max(1,ref[2][-1])))
        for p,counts in grouped.items():
            print(shape,p,*[round(statistics.median(r[i] for r in counts),4) for i in range(5)])
if __name__=='__main__':
    main()
