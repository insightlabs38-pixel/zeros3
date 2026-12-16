#!/usr/bin/env python3
"""Sweep a hypothetical call penalty; source bytes/pack calls are not latency."""
from fractions import Fraction
from pathlib import Path
import sys
def load(path):
    rows={}
    for l in Path(path).read_text().splitlines():
        if "MA4234 load " not in l:
            continue
        d=dict(s.split("=",1) for s in l.split("MA4234 load ",1)[1].split())
        k=d["family"],d["warm"],int(d["index"]),int(d["width"]),d["mode"]
        assert k not in rows
        rows[k]=int(d["packed"]),int(d["calls"])
        assert int(d["loose"])==int(d["loose_calls"])==0
    assert len(rows)==144, len(rows)
    return rows

def sweep(table):
    for key in sorted(table):
        fam,warm,index,width,mode=key
        if index!=1 or mode!="stock":
            continue
        old,top,new=[table[fam,warm,index,width,x] for x in ("stock","layout","base-layout")]
        assert old==top
        db,dc=(b-a for a,b in zip(old,new))
        if db*dc<0:
            cross=Fraction(-db,dc)
            relation=">" if dc<0 else "<"
            threshold=f"new_wins_{relation}{float(cross):.3f}"
        elif db<0 or dc<0:
            threshold="new_weakly_dominates"
        elif db>0 or dc>0:
            threshold="stock_weakly_dominates"
        else:
            threshold="tie"
        marks="".join("N" if db+dc*k<0 else "S" if db+dc*k>0 else "=" for k in
                      (0,4096,16384,65536,131072,1048576))
        yield fam,warm,width,*old,*new,db,dc,threshold,marks

for label,path in zip(("ordinary","race"),sys.argv[1:]):
    print(label,"family cached width old_B old_calls new_B new_calls delta_B delta_calls threshold_B_per_call choices_0_4k_16k_64k_128k_1m")
    for result in sweep(load(path)):
        print(*result)
