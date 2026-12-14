#!/usr/bin/env python3
"""Isolate exact graph-root arithmetic from advisory UUID lookup state."""
from collections import Counter
from dataclasses import dataclass
import json
import random

@dataclass(eq=False, frozen=True)
class Row:
    digest: int
    uuid: int

def aggregate(before,after,skip):
    digests,ids=Counter(),Counter()
    hints={}
    for seq,sign in ((before,-1),(after,1)):
        for row in seq[skip:]:
            digests[row.digest]+=sign
            ids[row.uuid]+=sign
            if sign>0:
                hints[row.uuid]=row.digest
    return ({k:v for k,v in digests.items() if v},
            {k:v for k,v in ids.items() if v}, hints,
            len(before)+len(after))

def prefix(before,after):
    out=0
    for a,b in zip(before,after):
        if a is not b:
            break
        out+=1
    return out

def main():
    r=random.Random(853)
    stats={}
    for mode in ('append','truncate-end','prune-front','mixed','equal-values-not-aliased'):
        cases=terms=saved=0
        for i in range(768):
            n=r.randrange(190)
            old=[Row(r.randrange(65),r.randrange(256)) for _ in range(n)]
            extra=[Row(r.randrange(65),r.randrange(256)) for _ in range(r.randrange(1,42))]
            cut=r.randrange(n+1)
            if mode=='append': new=old+extra
            elif mode=='truncate-end': new=old[:cut]
            elif mode=='prune-front': new=old[cut:]
            elif mode=='mixed': new=old[:cut]+extra+old[cut:]
            else:new=[Row(o.digest,o.uuid) for o in old]
            k=prefix(old,new)
            a=aggregate(old,new,0)
            b=aggregate(old,new,k)
            assert (a[0],a[1],a[3])==(b[0],b[1],b[3])
            cases+=1;terms+=a[3];saved+=2*k
        stats[mode]=dict(cases=cases,terms=terms,saved=saved)
    # An auxiliary consumer can need the UUID-to-digest hint even
    # when the selected UUID delta is zero. Arithmetic parity alone
    # does not license omitting the hint from that consumer.
    shared=Row(77,42)
    x=aggregate([shared],[shared],0)
    y=aggregate([shared],[shared],1)
    assert x[0]==y[0]=={} and x[1]==y[1]=={}
    assert x[2][42]==77 and 42 not in y[2]
    print(json.dumps(dict(lanes=stats,auxiliary_hint_control=True),indent=2))
if __name__=='__main__':
    main()
