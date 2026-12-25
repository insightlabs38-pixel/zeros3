from dataclasses import dataclass
from datetime import datetime,timedelta,timezone
from random import Random
import hashlib
from collections import defaultdict
@dataclass(frozen=True)
class Root:
    id:str
    when:datetime
    objects:tuple
def select(roots,asof,daily,weekly,pins):
    if asof.tzinfo is None or asof.utcoffset()!=timedelta(0) or min(daily,weekly)<0:
        raise ValueError("fixed UTC policy required")
    ids={r.id for r in roots}
    if len(ids)!=len(roots) or not pins<=ids:raise ValueError("unknown or duplicate root")
    if any(r.when.tzinfo is None or r.when.utcoffset()!=timedelta(0) or r.when>asof for r in roots):raise ValueError("invalid root timestamp")
    rows=sorted(roots,key=lambda r:(r.when,r.id),reverse=True)
    days={(asof-timedelta(days=i)).date() for i in range(daily)}
    weeks={(asof-timedelta(weeks=i)).date().isocalendar()[:2] for i in range(weekly)}
    keep=set(pins)
    if rows:keep.add(rows[0].id)
    for r in rows:
        day=r.when.date();week=day.isocalendar()[:2]
        if day in days:keep.add(r.id);days.remove(day)
        if week in weeks:keep.add(r.id);weeks.remove(week)
    assert keep<=ids
    return keep
def forecast(roots,keep,live,listing):
    seen={}
    for r in roots:
        local=set()
        for obj,size,proof in r.objects:
            if obj in local or size<=0 or listing.get(obj)!=(size,proof):raise ValueError("unverified root object")
            local.add(obj)
            if obj in seen and seen[obj][:2]!=(size,proof):raise ValueError("conflicting identity")
            old=seen.get(obj,(size,proof,False))
            seen[obj]=(size,proof,old[2] or r.id in keep)
    if not live<=listing.keys():raise ValueError("missing live object")
    candidates={obj for obj,(_,_,survives) in seen.items() if not survives and obj not in live}
    return candidates,sum(listing[o][0] for o in candidates)
def brute(roots,keep,live,listing):
    all_={o for r in roots for o,_,_ in r.objects}
    survive=live|{o for r in roots if r.id in keep for o,_,_ in r.objects}
    c=all_-survive
    return c,sum(listing[o][0] for o in c)
def make(seed,n):
    rng=Random(seed);asof=datetime(2026,1,4,16,tzinfo=timezone.utc)
    listing={i:(rng.randrange(1,65536),hashlib.sha256(str(i).encode()).hexdigest()) for i in range(2000)}
    roots=[];day=asof-timedelta(days=150)
    for i in range(n):
        day+=timedelta(minutes=rng.randrange(1,2100))
        if day>asof:break
        base=rng.sample(range(250),40)+rng.sample(range(250,2000),rng.randrange(1,70))
        rows=tuple((x,*listing[x]) for x in base)
        roots.append(Root(f"{i:08d}",day,rows))
    return roots,asof,listing,set(rng.sample(range(2000),40))
if __name__=="__main__":
    print("seed,roots,pinned,keep,eligible_root_only,forecast_bytes")
    for seed in range(32):
        roots,asof,listing,live=make(seed,300)
        pins={r.id for r in roots[::37]}
        k=select(roots,asof,7,4,pins)
        assert k==select(list(reversed(roots)),asof,7,4,pins)
        c,amount=forecast(roots,k,live,listing)
        assert (c,amount)==brute(roots,k,live,listing)
        assert not c&live and not c&{o for r in roots if r.id in k for o,_,_ in r.objects}
        print(seed,len(roots),len(pins),len(k),len(c),amount,sep=",")
        if roots:
            o,size,proof=roots[0].objects[0];bad=listing.copy();bad[o]=(size+1,proof)
            try:forecast(roots,k,live,bad)
            except ValueError:pass
            else:raise AssertionError("missing validation")
    # Boundary: year-crossing ISO week, tied creation times, future timestamps and all retained.
    t=datetime(2026,1,4,16,tzinfo=timezone.utc);p="p";q="q"
    rows=[Root(p,t-timedelta(days=1),()),Root(q,t-timedelta(days=1),())]
    assert select(rows,t,7,4,set())=={q}
    assert select(rows,t,0,0,{p})=={p,q}
    try:select([Root("future",t+timedelta(seconds=1),())],t,7,4,set())
    except ValueError:pass
    else:raise AssertionError("future root")
