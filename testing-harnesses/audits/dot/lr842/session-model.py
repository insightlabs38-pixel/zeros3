#!/usr/bin/env python3
"""Snapshot-session admission geometry, preserving token and byte caps."""
import json,random,sys
from pathlib import Path
from collections import Counter

NMAX=4
LIMIT=256<<20

def trial(rows,shared,events,mult):
    live={}
    admitted=Counter()
    charge=peak=0
    for now,stamp,i,g,stay in events:
        for session,(end,key,cost) in list(live.items()):
            if end<=now:
                del live[session]
                if not shared or not any(k==key for _,k,_ in live.values()):
                    charge-=cost
        n,bytes_=rows[i]
        n*=mult;bytes_*=mult
        key=(i,g)
        reuse=bool(shared and any(k==key for _,k,_ in live.values()))
        if len(live)>=NMAX or charge+(0 if reuse else bytes_)>LIMIT:
            admitted["fallback_sessions"]+=1
            # Existing sessionless route validates the descriptor again at each describe.
            admitted["fallback_per_object_decodes"]+=n
            continue
        charge+=0 if reuse else bytes_
        peak=max(peak,charge)
        live[stamp]=(now+stay,key,bytes_)
        admitted["accepted_sessions"]+=1
        admitted["shared_admissions"]+=reuse
        expected=sum({key:cost for _,key,cost in live.values()}.values()) if shared else sum(cost for _,_,cost in live.values())
        assert charge==expected and charge<=LIMIT and len(live)<=NMAX
    return dict(admitted,peak=peak,opens_validate=len(events))

def main():
    raw=json.loads(Path(sys.argv[1]).read_text())
    # Restore key sets based on actual released tar path names. Scale factors are modeled
    # independent disjoint namespaces with the same path-length geometry, not a trace.
    rows=[(k["original"]["rows"],k["original"]["flat_bytes"]+40*k["original"]["rows"]-4)
       for group,k in sorted(raw.items()) if group.endswith(".tar.gz")]
    hot=max(range(len(rows)),key=lambda i:rows[i][0])
    assert len(rows)==4
    out={}
    for lane,same,edits in (("shared_immutable",90,False),("shared_generations",90,True),("spread",25,False)):
        rng=random.Random(84001);ts=0;events=[]
        for stamp in range(2400):
            ts+=rng.randrange(1,14)
            i=hot if rng.randrange(100)<same else rng.randrange(len(rows))
            g=(stamp//4) if edits and i==hot else 0
            events.append((ts,stamp,i,g,rng.randrange(7,50)))
        for m in (1,8,16,24):
            old=trial(rows,False,events,m)
            new=trial(rows,True,events,m)
            assert old["opens_validate"]==new["opens_validate"]
            out[f"{lane}/{m}"]={"stock":old,"sharing":new}
    print(json.dumps({"units":[dict(rows=n,charged_bytes=b) for n,b in rows],"max_tokens":NMAX,"max_charge":LIMIT,"scenarios":out},indent=2,sort_keys=True))
if __name__=="__main__":main()
