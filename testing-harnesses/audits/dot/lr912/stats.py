"""Summarize adjacent pairs without treating first/last controls as one arm."""
from pathlib import Path
from statistics import median
import re

raw=Path(__file__).resolve().parent/"raw"
pairs={}
records={}
for i in range(3):
    arms=("stock","direct","direct","stock") if i%2==0 else ("direct","stock","stock","direct")
    for slot,arm in enumerate(arms):
        target=raw/f"{i}-{slot}-{arm}.log"
        observed=0
        for m in re.finditer(r"LR912 exact name=([^ ]+) bytes=(\d+) round=\d+ arm=\d+ chunks=(\d+) ns=(\d+) pipe=(\d+) gated=(\d+) physical=(\d+)",target.read_text()):
            name,n,ch,ns,pipe,gate,phy=m.groups()
            row=(int(n),int(ch),int(phy),int(pipe))
            prior=records.setdefault(name,row)
            assert prior==row, (name,prior,row)
            key=(i,slot//2)
            side=pairs.setdefault(name,{}).setdefault(key,{})
            assert arm not in side
            side[arm]=(int(ns)/1e6,int(gate),slot)
            observed+=1
        assert observed==7
for name,d in sorted(pairs.items()):
    assert len(d)==6
    rel={"direct-first":[],"stock-first":[]}
    gates=set()
    control,direct=[],[]
    for v in d.values():
        a,g0,p=v["stock"];b,g1,q=v["direct"]
        assert g0==0
        gates.add(g1);control.append(a);direct.append(b)
        order="direct-first" if q<p else "stock-first"
        rel[order].append(round(100*(b/a-1),2))
    print(name,"medians_ms",round(median(control),2),round(median(direct),2),
          "changes_pct_by_order",rel,"gate_counts",sorted(gates),"exact_bytes_chunks_physical_pipe",records[name])
