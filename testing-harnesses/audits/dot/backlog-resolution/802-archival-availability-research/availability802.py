from dataclasses import dataclass
from enum import Enum,auto
from datetime import datetime,timedelta,timezone
class State(Enum):
    ONLINE=auto();OFFLINE=auto();PENDING=auto();TEMPORARY=auto();UNKNOWN=auto();MISSING=auto()
@dataclass(frozen=True)
class Observation:
    repo:str; key:str; version:str; size:int; state:State; observed:datetime; expiry:datetime|None=None; verified_payload:bool=False
def classify(o,now,min_window,max_age):
    if o.observed.tzinfo is None or now.tzinfo is None or o.observed>now or now-o.observed>max_age or o.size<0 or not o.repo or not o.key:
        return State.UNKNOWN
    if o.state==State.TEMPORARY:
        if o.expiry is None or o.expiry.tzinfo is None:return State.UNKNOWN
        if o.expiry<=now+min_window:return State.UNKNOWN
    return o.state
def plan(observations,now,min_window,max_age):
    unique={}
    for o in observations:
        k=(o.repo,o.key,o.version)
        v=classify(o,now,min_window,max_age)
        if k in unique and unique[k]!=(o.size,v):raise ValueError("conflicting observation; recheck")
        unique[k]=(o.size,v)
    summary={s:(0,0) for s in State}
    for size,state in unique.values():
        n,b=summary[state];summary[state]=n+1,b+max(0,size)
    return summary
def eligible_for_explicit_review(o,now):
    # This only identifies a known offline object that could be presented for operator review.
    # It never grants cost authority, sends requests, or marks proof.
    return classify(o,now,timedelta(minutes=10),timedelta(minutes=5))==State.OFFLINE
if __name__=="__main__":
    from itertools import product
    now=datetime(2026,12,24,10,tzinfo=timezone.utc);n=0
    for state,age,expiry,proof in product(State,(-1,0,3,6),(None,-1,0,5,11,60),(False,True)):
        o=Observation("test","local-object","version",4096,state,now-timedelta(minutes=age),None if expiry is None else now+timedelta(minutes=expiry),proof)
        v=classify(o,now,timedelta(minutes=10),timedelta(minutes=5))
        if age<0 or age>5:assert v==State.UNKNOWN
        elif state==State.TEMPORARY:
            assert v==(State.TEMPORARY if expiry is not None and expiry>10 else State.UNKNOWN)
        else:assert v==state
        assert eligible_for_explicit_review(o,now)==(state==State.OFFLINE and 0<=age<=5)
        p=plan([o,o],now,timedelta(minutes=10),timedelta(minutes=5))
        assert p[v]==(1,4096) and sum(x[0] for x in p.values())==1
        n+=1
    a=Observation("test","local-object","v1",4096,State.OFFLINE,now)
    b=Observation("test","local-object","v2",4096,State.PENDING,now)
    assert sum(v[0] for v in plan([a,b],now,timedelta(minutes=1),timedelta(minutes=5)).values())==2
    try:plan([a,Observation("test","local-object","v1",4097,State.ONLINE,now)],now,timedelta(minutes=1),timedelta(minutes=5))
    except ValueError:pass
    else:raise AssertionError("conflicting identity must recheck")
    print(f"{n} state/age/expiry/proof combinations and version/dedup/conflict controls passed. No provider operations.")
