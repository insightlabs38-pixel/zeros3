"""Exact finite next-wave lower bound after identical request history.

All old and new objects have been requested before the fork. The cache may
keep any whole objects that fit, even with ideal past scheduling. After the
fork, either the old or the new wave is read once. A miss costs missing pages;
nothing is prefetched into the cache between the decision and the wave.
This is not an online replacement simulator.
"""
from itertools import product

families = {
    "uniform": ([4]*8,[4]*8),
    "size-reverse": ([1,1,2,3,5,6,7,11],[11,7,6,5,3,2,1,1]),
    "old-spiky": ([1,1,1,1,1,1,1,25],[4]*8),
    "new-spiky": ([4]*8,[1,1,1,1,1,1,1,25]),
    "unequal-bytes": ([5]*8,[2,2,2,2,6,6,6,6]),
}

def subsets(ws):
    return [sum(b*w for b,w in zip(bits,ws)) for bits in product((0,1),repeat=len(ws))]

def greedy(ws,b):
    saved=0
    for w in ws:
        if saved+w<=b:
            saved+=w
    return saved

print("case\tbudget_pages\toracle_old_misses\toracle_new_misses\tminimax_worst_miss\thalf_byte_greedy_worst_miss\tminimum_service_choice")
for case,(a,b) in families.items():
    aa,bb=subsets(a),subsets(b)
    sa,sb=sum(a),sum(b)
    for cap in (16,25,32,41,48):
        states=[(x,y) for x in aa for y in bb if x+y<=cap]
        oracle_a=min(sa-x for x,_ in states)
        oracle_b=min(sb-y for _,y in states)
        worst,x,y=min((max(sa-x,sb-y),x,y) for x,y in states)
        half=max(sa-greedy(a,cap//2),sb-greedy(b,cap-cap//2))
        print(case,cap,oracle_a,oracle_b,worst,half,f"{x},{y}",sep="\t")
        assert worst>=max(oracle_a,oracle_b)
        assert worst>=max(0,(sa+sb-cap+1)//2)
        assert half>=worst
