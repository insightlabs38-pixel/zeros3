#!/usr/bin/env python3
"""Model a planned transaction-unit group split at submission boundaries.
The sizing unit is artificial. This never opens an engine or writes a log.
"""
from collections import defaultdict
from dataclasses import dataclass
import json
import random

CAP = 29

@dataclass(frozen=True)
class Op:
    key: int
    value: str
    condition: str
    cost: int

def validate(subs):
    current,plans=[],[]
    state={}
    for ix,sub in enumerate(subs):
        accepted,errors=[],[]
        for j,op in enumerate(sub):
            old=state.get(op.key,"")
            if op.condition=="exists" and not old:
                errors.append((j,"absent"))
                continue
            if op.condition=="absent" and old:
                errors.append((j,"present"))
                continue
            if not op.value and not old:
                continue
            accepted.append((j,op,old))
            if op.value:
                state[op.key]=op.value
            else:
                state.pop(op.key,None)
        plans.append((ix,accepted,errors,sum(op.cost for _,op,_ in accepted)))
    return plans

def partition(plans,cap):
    pieces=[];piece=[];cost=0
    for p in plans:
        if p[3]>cap:
            # Conservative isolated experimental scope: a submission
            # that cannot fit by itself uses the existing rejection
            # route. Never reuse an all-success plan beyond that point.
            if piece:
                pieces.append(piece)
            return pieces,p[0]
        if piece and cost+p[3]>cap:
            pieces.append(piece);piece=[];cost=0
        piece.append(p);cost+=p[3]
    if piece:
        pieces.append(piece)
    return pieces,len(plans)

def apply(pieces,before_fail):
    seen={};history=defaultdict(list);complete=[];res={}
    count=0
    for piece in pieces[:before_fail]:
        for i,accepted,errors,_ in piece:
            for j,op,old in accepted:
                assert seen.get(op.key,"")==old,(i,j,op,old,seen)
                if old:
                    history[op.key].append((count,old))
                count+=1
                if op.value:
                    seen[op.key]=op.value
                else:
                    seen.pop(op.key,None)
            complete.append(i)
            res[i]=tuple(errors)
    return seen,dict(history),complete,res

def scenario(rng):
    return [[Op(rng.randrange(6),rng.choice(("","x","y","z")),rng.choice(("allow","exists","absent")),rng.randint(1,17))
             for _ in range(rng.randint(0,7))] for _ in range(rng.randint(1,18))]

def main():
    rng=random.Random(850)
    source=2000;checks=reject=multi=lost=0
    for i in range(source):
        ops=scenario(rng);work=validate(ops)
        pieces,stop=partition(work,CAP)
        expected=list(range(stop))
        assert [p[0] for c in pieces for p in c]==expected
        assert all(sum(p[3] for p in c)<=CAP for c in pieces)
        reject+=stop<len(ops)
        multi+=len(pieces)>1
        for cut in range(len(pieces)+1):
            prefix=sum(len(c) for c in pieces[:cut])
            # Recompute the prefix independently without residual plans.
            oracle=apply([validate(ops[:prefix])],1)
            assert apply(pieces,cut)==oracle
            checks+=1
            if 0<cut<len(pieces):
                lost+=len(oracle[2])
    print(json.dumps({"source_groups":source,"exact_failure_cuts":checks,
                      "groups_with_oversize_submission":reject,"multi_piece_groups":multi,
                      "durable_submission_results_a_blanket_failure_would_mislabel":lost},indent=2))
if __name__=="__main__":
    main()
