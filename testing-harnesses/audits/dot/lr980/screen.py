"""Byte-time lower bound; inputs are paired physical receipts plus modeled savings."""
from fractions import Fraction as Q
import json
from pathlib import Path
import re

root=Path(__file__).resolve().parent.parent
def fixture(phase):
    receipt=(root/"ma4104"/"raw"/(phase+".log")).read_text()
    rows={}
    for m in re.finditer(r"MA4104 family=pythia mode=(\S+)[^\n]*? alloc=(\d+) files=",receipt):
        rows[m[1]]=int(m[2])
    p=re.search(r"MA4104 price family=pythia lane=archive cdc=(\d+) current=(\d+) planned=(\d+)",receipt)
    current,planned=int(p[2]),int(p[3])
    assert rows["cdc"]==rows["mixed-no-rep"] and len({rows[k] for k in ("mixed","archive","mixed-joint","mixed-no-delta")})==1
    return rows["cdc"],rows["archive"],current-planned
assert fixture("focus")==fixture("race")
baseline,inflated,predicted=fixture("focus")
D=inflated-baseline
assert (baseline,inflated,D,predicted)==(1445888,2076672,630784,209449)

# Expected byte-time difference per one unit of horizon:
# D * lag - assured_saved_bytes * (1-lag) + W.
# For uncertain reclaim, a miss leaves D outstanding until expiry, never saving.
# W is an explicit separately assumed one-time cost converted to byte-time/H,
# not observed device writes or a cloud price.
def break_even(s,prob,cost):
    # If the opportunity fails, the elevated footprint is never recovered.
    after=(1-prob)*D-prob*s
    return (-(cost+after)/(D-after)) if cost+after<0 else None
def pct(x):
    return float(x*100) if x is not None else None
rows=[]
for f in (Q(1,4),Q(1,2),Q(3,4),Q(1)):
    s=f*predicted
    for p in (Q(1,2),Q(3,4),Q(9,10),Q(1)):
        for w in (0,Q(1,10)*predicted,Q(1,4)*predicted):
            l=break_even(s,p,w)
            if l is not None:
                assert D*l+((1-p)*D-p*s)*(1-l)+w==0
                assert 0<l<1
            rows.append(dict(savings_realized=pct(f),finish_probability=pct(p),
                             normalized_extra_cost_byte_equivalent=float(w),
                             max_lag_percent=pct(l)))
print(json.dumps(dict(baseline=baseline,inflated=inflated,predicted_savings=predicted,
                      break_even=rows),indent=2))
