#!/usr/bin/env python3
"""Costed modeling of ZeroS3's read metadata cache; no live S3 workload."""
import collections
import heapq
import random

K=1024
M=K*K
POLICIES=("fifo","lru","repeat-lru","gds","repeat-gds","repeat-gds-half","probation-lru","probation-gds")

def descriptors(seed):
    r=random.Random(seed)
    # Modes observed in native audits plus controlled extrapolation. Costs are
    # approximate per miss, separate from the computed resident charge.
    d={}
    for i in range(60000):
        shape=i%17
        if shape<9:
            wire=r.choice([2,4,8,16])*K
            derived=r.choice([8,16,32,64])*K
            paid=r.choice([12,22,35,55])
        elif shape<14:
            wire=r.choice([6,15,42,90])*K
            derived=r.choice([128,256,512,1024])*K
            paid=r.choice([700,1400,2900,6400])
        elif shape<16:
            wire=r.choice([48,90,170])*K
            derived=r.choice([1536,2138,3072])*K
            paid=r.choice([8000,13000,16000])
        else:
            wire=r.choice([400,800,1400])*K
            derived=r.choice([4,5,6])*M
            paid=r.choice([18000,24000])
        d[i]=((4*wire+256,20+wire//480),(derived,paid))
    return d

def queries(kind,seed):
    r=random.Random(seed)
    Q=8000
    for lane in range(4):
        if kind=="pairs":
            for i in range(Q//2):
                yield lane*(Q//2)+i
                yield lane*(Q//2)+i
            continue
        base=96*lane if kind=="drift" else 0
        population=list(range(base,base+96))
        # A changed order and shift exercise eviction under policy lag.
        if kind=="drift":r.shuffle(population)
        w=[1/(i+1)**.91 for i in range(len(population))]
        picks=iter(r.choices(population,weights=w,k=Q))
        for j in range(Q):
            if kind=="scan" and j%3000>=900 and j%3000<2300:
                yield 2000+lane*Q+j
            elif kind=="drift" and j%11==0:
                yield 2000+lane*Q+j
            elif j%20==0:
                yield r.randint(400,1900)
            else:
                yield next(picks)

def replay(requests, keys, cap, policy, profile):
    mem=collections.OrderedDict()
    ghost=collections.OrderedDict()
    trial=collections.OrderedDict()
    heap=[]
    age=0.0;serial=0
    used=peak=total_work=miss_work=put=evict=filtered=oversize=used_trial=0
    hits=[0,0]; misses=[0,0]; dwork=[0,0]
    cost_mode=policy.endswith("gds") or policy.endswith("gds-half")
    limit=cap//(2 if policy.endswith("half") else 4)
    ghost_reserve=4096*48 if policy.startswith("repeat") else 0
    trial_cap=cap//10 if policy.startswith("probation") else 0
    payload_budget=cap-ghost_reserve-trial_cap

    def rank(key,size,work):
        nonlocal serial
        serial+=1
        priority=age+(work/size)
        if len(heap)>4*len(mem)+512:
            heap[:]=[q for q in heap if q[2] in mem and mem[q[2]][2]==q[1]]
            heapq.heapify(heap)
        heapq.heappush(heap,(priority,serial,key))
        return serial

    for i in requests:
        for domain,(size,work) in enumerate(keys[i]):
            if cost_mode:
                size+=64 # modeled extra priority bookkeeping
            if profile=="flat":
                work=1000
            total_work+=work
            key=(i,domain)
            if key in mem:
                hits[domain]+=1
                if cost_mode:
                    mem[key]=(size,work,rank(key,size,work))
                elif policy!="fifo":
                    mem.move_to_end(key)
                continue
            if key in trial:
                used_trial-=trial.pop(key)
                hits[domain]+=1
            else:
                misses[domain]+=1
                miss_work+=work;dwork[domain]+=work
                if size>limit:
                    oversize+=1
                    continue
                if policy.startswith("repeat") and domain==1:
                    seen=key in ghost
                    ghost[key]=None
                    ghost.move_to_end(key)
                    if len(ghost)>4096:
                        ghost.popitem(last=False)
                    if not seen:
                        filtered+=1
                        continue
                if domain==1 and trial_cap and size<=trial_cap:
                    while used_trial+size>trial_cap:
                        _, old_bytes=trial.popitem(last=False)
                        used_trial-=old_bytes;evict+=1
                    trial[key]=size
                    used_trial+=size;put+=1
                    peak=max(peak,used+used_trial)
                    continue
            while used+size>payload_budget:
                if cost_mode:
                    while True:
                        aa,seq,v=heapq.heappop(heap)
                        if v in mem and mem[v][2]==seq:
                            age=aa
                            old=mem.pop(v)
                            break
                else:
                    _,old=mem.popitem(last=False)
                used-=old[0];evict+=1
            mem[key]=(size,work,rank(key,size,work) if cost_mode else 0)
            used+=size;put+=1;peak=max(peak,used+used_trial)

    assert used==sum(x[0] for x in mem.values())<=payload_budget
    assert used_trial==sum(trial.values())<=trial_cap
    assert peak+ghost_reserve<=cap
    assert sum(hits)+sum(misses)==len(requests)*2
    return (*hits,*misses,miss_work,total_work,*dwork,put,evict,filtered,oversize,peak+ghost_reserve,
            round(1-miss_work/total_work,6))

def main():
    print("trace\tseed\tMB_budget\tprofile\tpolicy\traw_hits\tderived_hits\traw_misses\tderived_misses\tmiss_us\tdemand_us\traw_miss_us\tderived_miss_us\tinserts\tevicts\tfirst_touch_bypass\tsize_bypass\tpeak_B\tsaved_work_frac")
    for seed in [219,221]:
        catalog=descriptors(seed)
        for kind in ("steady","scan","drift","pairs"):
            requests=list(queries(kind,seed+1))
            for cap in (8,32,64):
                for profile in ("measured-shape","flat"):
                    for policy in POLICIES:
                        print(kind,seed,cap,profile,policy,*replay(requests,catalog,cap*M,policy,profile),sep="\t")

if __name__=="__main__":
    main()
