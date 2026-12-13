#!/usr/bin/env python3
"""Summarize same-cap rows; count only true multi-metric dominance."""
from collections import defaultdict
from pathlib import Path
import csv
import json
import sys

METRICS=("rewritten","final","peak","roots_packs")
POLICIES=(("fixed",2),("fixed",3),("online",2),("online",3),("oracle",2),("oracle",3))

def number(row,key):
    return int(row[key])

def classify(stock,candidate):
    delta={k:number(candidate,k)-number(stock,k) for k in METRICS}
    return delta, all(v<=0 for v in delta.values()) and any(v<0 for v in delta.values())

def main(paths):
    doc={}
    for f in paths:
        rows=defaultdict(dict)
        for r in csv.DictReader(f.open()):
            k=tuple(r[v] for v in ("scenario","target","rewrite_cap","head_cap"))
            if k[1]!=k[3]:
                continue
            rows[k][r["policy"],int(r["streams"])]=r
        assert len(rows)==18,(f,len(rows))
        result=[]
        for (lane,target,cap,head),entries in rows.items():
            base=entries["fifo",1]
            assert len(entries)==7 and int(base["open_peak"])<=int(head)
            for policy in POLICIES:
                x=entries[policy]
                assert int(x["open_peak"])<=int(head)
                delta,dominance=classify(base,x)
                assert number(x,"live")==number(base,"live")
                result.append({"lane":lane,"target":int(target),"rewrite_cap":int(cap),
                    "policy":policy[0],"streams":policy[1],
                    "base":{k:number(base,k) for k in METRICS},
                    "delta":delta,"dominates":dominance})
        rollup={}
        for lane in sorted({r["lane"] for r in result}):
            rollup[lane]={}
            for policy,streams in POLICIES:
                group=[r for r in result if (r["lane"],r["policy"],r["streams"])==(lane,policy,streams)]
                assert len(group)==6
                rollup[lane][f"{policy}-{streams}"]={
                    "dominates":sum(x["dominates"] for x in group),
                    "unchanged":sum(not any(x["delta"].values()) for x in group),
                    "min":{k:min(x["delta"][k] for x in group) for k in METRICS},
                    "max":{k:max(x["delta"][k] for x in group) for k in METRICS},
                }
        doc[f.stem]={"counts":rollup,
            "four_mib":[r for r in result if r["target"]==r["rewrite_cap"]==4<<20]}
    print(json.dumps(doc,separators=(",",":")))

if __name__=="__main__":
    main([Path(p) for p in sys.argv[1:]])
