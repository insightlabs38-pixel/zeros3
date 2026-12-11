"""Offline comparisons from one native capture of exact pack costs and scores."""
from collections import defaultdict
from fractions import Fraction
from random import Random
from statistics import median
import sys

groups=defaultdict(dict)
for line in open(sys.argv[1]):
    marker=' LR497 facts '
    if marker not in line: continue
    d=dict(x.split('=',1) for x in line.split(marker,1)[1].split())
    group=groups[d['mixed'],d['cold']]
    p=d['pack']
    assert p not in group
    group[p]={k:int(v) for k,v in d.items() if k not in ('mixed','cold','pack')}
assert len(groups)==4

def select(order, table, cap, want):
    used=covered=0
    for k in order:
        p=table[k]
        c=p['cost']
        if used+c <= cap:
            used+=c
            covered+=p[want]
    return covered,used

for (mixed,cold),t in sorted(groups.items()):
    assert all(x['cost']>0 for x in t.values())
    def score(k,full=False):
        head=sorted((p for p,v in t.items() if v[k]),key=lambda p:(-Fraction(t[p][k],t[p]['cost']),p))
        return head+(sorted((p for p,v in t.items() if not v[k]),key=lambda p:(t[p]['cost'],p)) if full else [])
    old=score('old')
    filled=score('old',True)
    size_first=sorted(t,key=lambda p:(t[p]['cost'],p))
    d256=score('digest256')
    d4096=score('digest4096')
    orders=[]
    for seed in range(128):
        o=sorted(t);Random(seed+109).shuffle(o);orders.append(o)
    for want in ('stable','shifted','uniform'):
        full=sum(v[want] for v in t.values())
        assert full>0
        def show(pair):
            hit,used=pair
            return f'{100*hit/full:.2f}%/{used/1048576:.3f}MiB'
        for cap in (2<<20,4<<20,8<<20):
            fits=select(d256,t,cap,want)
            fits_big=select(d4096,t,cap,want)
            random=sorted(select(o,t,cap,want)[0] for o in orders)
            print(f'mixed={mixed} cold={cold} {want} cap={cap>>20}MiB',
                  'old',show(select(old,t,cap,want)),
                  'old-fill',show(select(filled,t,cap,want)),
                  'size',show(select(size_first,t,cap,want)),
                  'digest256',show(fits),'digest4096',show(fits_big),
                  'old-fill-under-256-cost',show(select(filled,t,fits[1],want)),
                  'hindsight',show(select(score(want),t,cap,want)),
                  f'random=p10:{100*random[12]/full:.2f}%,p50:{100*median(random)/full:.2f}%,p90:{100*random[115]/full:.2f}%')
