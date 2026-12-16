#!/usr/bin/env python3
"""Illustrative policy costs: real measured root shapes, synthetic requests."""
from collections import Counter, OrderedDict
from pathlib import Path
import hashlib,random,sys
f=Path(sys.argv[1]);expected=sys.argv[2]
assert hashlib.sha256(f.read_bytes()).hexdigest()==expected
rows={}
for l in f.read_text().splitlines()[1:]:
    shape,budget,roots,hits,charge,offsets,heap=l.split()
    if budget!='1073741824':continue
    count=int(roots.split(':')[0])
    wire=(int(charge.split(':')[0])//count-512)//6
    field=int(heap.split(':')[0])//count
    rows[shape]={'stock':6*wire+512,'calibrated':min(6*wire+512,2*field+512),'heap':field,'wire':wire}

# A parsed representation is a hypothetical competing entry, not a
# heap measurement from MA4298. Stock charges 4*wire+256 for that type.
rows['rep']={'wire':32768,'stock':131328,'calibrated':131328,'heap':98304}
def traces():
    rng=random.Random(842)
    # Hot archival roots plus tiny real opaque roots.
    calm=[('modeled-large',i) for i in range(24)] + [('real-opaque',i) for i in range(72)]
    # A frequently accessed parsed representation set interrupted by
    # a pass over descriptor-heavy roots that are rarely reused.
    pulse=[]
    for i in range(4608):
        pulse.append(('rep',i%14))
        if i%3==0:pulse.append(('modeled-mid',i//3))
    # Mixed repeated mid-size roots, hotter parsed objects, and long
    # scans of large roots. All sequences fixed and known.
    mixed=[]
    for r in range(40):
        mixed.extend(('rep',rng.randrange(40)) for _ in range(64))
        mixed.extend(('modeled-mid',(r+k)%48) for k in range(18))
        mixed.extend(('modeled-large',k) for k in range(24))
        mixed.extend(('real-opaque',rng.randrange(80)) for _ in range(96))
    return {'root_repeat':calm*28,'parsed_with_cold_root_scan':pulse,'mixed_burst':mixed}

def replay(t,budget,policy,resident_limit=None):
    held=OrderedDict();cost=heap=peak=0
    hits,miss=Counter(),Counter()
    reload=0
    for key in t:
        kind=key[0]
        x=rows[kind]
        if key in held:
            hits[kind]+=1
            continue
        miss[kind]+=1
        reload+=x['wire']
        add=x[policy]
        if add>budget//4 or resident_limit is not None and x["heap"]>resident_limit:continue
        while cost+add>budget or resident_limit is not None and heap+x["heap"]>resident_limit:
            k,y=held.popitem(last=False)
            cost-=y[policy];heap-=y['heap']
        held[key]=x
        cost+=add;heap+=x['heap'];peak=max(peak,heap)
        assert cost<=budget
    assert sum(hits.values())+sum(miss.values())==len(t)
    return sum(hits[k] for k in hits if k!='rep'),hits['rep'],reload,peak
print('type stock_charge proposed_charge calibrated_heap serialized_B')
for k,v in rows.items():print(k,*(v[i]for i in ('stock','calibrated','heap','wire')))
print('scenario nominal_bytes requests stock:calibrated:equalheap_root_hits rep_hits reload_bytes peak_heap')
for name,t in traces().items():
    for budget in (2<<20,8<<20,32<<20,96<<20):
        a,b=(replay(t,budget,k) for k in ('stock','calibrated'))
        c=replay(t,budget,'calibrated',a[-1])
        assert c[-1]<=a[-1]
        print(name,budget,len(t),*(f'{x}:{y}:{z}'for x,y,z in zip(a,b,c)))
