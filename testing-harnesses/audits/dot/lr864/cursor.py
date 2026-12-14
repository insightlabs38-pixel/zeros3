#!/usr/bin/env python3
"""Exact membership-only model, not a proof of current media health."""
from collections import Counter
from hashlib import sha256
import json
from random import Random


def fingerprint(seq):
    h=sha256()
    for tier, name in seq:
        h.update(bytes([tier]))
        h.update(name)
    return h.digest()


def pack(rng):
    return rng.randrange(3), rng.randbytes(32)


def cut(rows,n):
    prefix=tuple(sorted(rows)[:n])
    return prefix[-1],fingerprint(prefix),fingerprint(sorted(rows)),set(prefix)


def resume(rows, token, policy, n=None):
    last, proof, all_proof, _ = token
    rows=sorted(rows)
    if last not in rows:
        return None
    k=rows.index(last)+1
    if policy=="prefix" and fingerprint(rows[:k])!=proof:
        return None
    if policy=="full" and fingerprint(rows)!=all_proof:
        return None
    return rows[k:] if n is None else rows[k:k+n]


def trial(seed, case):
    rng=Random(seed)
    orig=set(pack(rng) for _ in range(64+seed%8*16))
    initial=sorted(orig)
    n=max(1,len(initial)//3)
    marker,prefix,all_proof,done=cut(orig,n)
    # Generated IDs on each side (no same-ID content replacement).
    hi,lo=pack(rng),pack(rng)
    while hi<=marker or hi in orig: hi=pack(rng)
    while lo>marker or lo in orig: lo=pack(rng)
    after=set(orig)
    if case=="add_before": after.add(lo)
    if case=="add_after": after.add(hi)
    if case=="remove_before": after.remove(initial[n//2])
    if case=="remove_after": after.remove(initial[n+1])
    if case=="remove_cursor": after.remove(marker)
    if case=="phase_swap":
        after.remove(initial[n+1]);after.add(lo)
    rec=Counter()
    for p in ("stock","full","prefix"):
        more=resume(after,(marker,prefix,all_proof,done),p)
        if more is None:
            rec[p+"_refused"]+=1
            continue
        miss=after-(done|set(more))
        rec[p+"_accepted"]+=1
        if miss:
            rec[p+"_lost_active_members"]+=len(miss)
        assert p=="stock" or not miss
    return rec


def multicut(seed):
    """Current observed final cohort, with independent exact sets as oracle."""
    rng=Random(864_100+seed)
    rows=set(pack(rng) for _ in range(72+seed%17))
    k=5+seed%7
    marker,proof,whole,verified=cut(rows,k)
    checks=0
    for step in range(30):
        new=pack(rng)
        if step%4==0 and new>marker:
            rows.add(new)
        if step%3==0 and len(rows)>12:
            suffix=[x for x in sorted(rows) if x>marker]
            if suffix: rows.remove(suffix[-1])
        arr=resume(rows,(marker,proof,whole,verified),"prefix",k)
        assert arr is not None
        if not arr:
            assert rows<=verified
            return checks+1
        verified.update(arr)
        marker=arr[-1]
        proof=fingerprint(x for x in sorted(rows) if x<=marker)
        assert set(x for x in rows if x<=marker)<=verified
        checks+=1
    raise AssertionError("seed did not terminate")


profiles=["stable","add_before","add_after","remove_before","remove_after","remove_cursor","phase_swap"]
result={}
for case in profiles:
    acc=Counter()
    for seed in range(128):
        acc.update(trial(864_000+seed,case))
    result[case]=dict(sorted(acc.items()))
print(json.dumps({"scope":"listed immutable pack identities, not temporal media health",
                  "single_cut_trials":len(profiles)*128,
                  "distinct_multi_cut_passes":128,
                  "verified_multi_cut_boundaries":sum(multicut(s) for s in range(128)),
                  "cases":result},indent=2))
