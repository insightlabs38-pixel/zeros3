#!/usr/bin/env python3
"""Count eligibility rows, not storage reads or native elapsed time."""
import json

def simulate(scenario,n,period,hours=72):
    # hour values correspond to UTC; expiration after one day uses the
    # same midnight floor and strict older-than test as the implementation.
    now=0
    matching=scenario not in ("unrelated","write-churn")
    data={i:(-23,matching) for i in range(n)}
    if scenario!="expiry-burst":
        data={i:(71,matching) for i in range(n)}
    seq=0;last_clean=0;last_full=0
    cache=None
    stats=dict(ticks=0,idle_probes=0,stock_rows=0,memo_rows=0,hits=0,passes=0,abort_rows=0)
    for now in range(period,hours+1,period):
        stats["ticks"]+=1
        if scenario=="write-churn":
            seq+=1
        cutoff=(now//24)*24-24
        seen=(seq==last_clean and now-last_full<24)
        if seen:
            stats["idle_probes"]+=1
            old=False
            for created,match in data.values():
                stats["stock_rows"]+=1
                if match and created<cutoff:
                    old=True;break
            if cache is not None and cache[0]==seq:
                stats["hits"]+=1
                got=cache[1] is not None and cache[1]<cutoff
            else:
                first=None;got=False
                for created,match in data.values():
                    stats["memo_rows"]+=1
                    if match and created<cutoff:
                        got=True;break
                    if match and (first is None or created<first):
                        first=created
                cache=None if got else (seq,first)
            assert old==got
            if not old:continue
        stats["passes"]+=1
        expired=[]
        for i,(created,match) in data.items():
            stats["abort_rows"]+=1
            if match and created<cutoff:
                expired.append(i)
                if len(expired)==128:break
        for i in expired:del data[i]
        seq+=len(expired)
        last_full,last_clean=now,seq
    return dict(scenario=scenario, roster=n,period_hours=period,**stats)

for scenario in ("young","unrelated","expiry-burst","write-churn"):
    for n in (2048,65536):
        for h in (1,6):
            print(json.dumps(simulate(scenario,n,h),sort_keys=True))
