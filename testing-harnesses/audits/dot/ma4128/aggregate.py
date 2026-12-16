import json
from pathlib import Path
import re
from statistics import median
import sys

here=Path(__file__).resolve().parent
pat=re.compile(r"MA4128 planner shape=(\S+) heap=(\S+) round=(\d+) arm=(\d+) ns=(\d+) alloc=(\d+) gc=(\d+) pause_ns=(\d+) plan=(\d+)")

def parse(phase,repeat):
    text=(here/"raw"/(phase+".log")).read_text()
    assert text.count("MA4128 exact:")==2
    d={}
    for shape,cap,rnd,arm,ns,b,gc,pa,bytes_planned in pat.findall(text):
        rows=d.setdefault((shape,cap),{})
        key=int(rnd),int(arm)
        assert key not in rows
        rows[key]=(int(ns),int(b),int(gc),int(pa),int(bytes_planned))
    assert len(d)==6
    for v in d.values():
        assert set(v)=={(r,a) for r in range(repeat) for a in (0,3)}
        assert len({x[-1] for x in v.values()})==1
    return d

focus=parse("focus",4)
race=parse("race",1)
assert set(focus)==set(race)
rows=[]
for (shape,cap),d in focus.items():
    vals=[]
    for arm in (0,3):
        group=[d[r,arm] for r in range(4)]
        ns,b,gc,pa,p=map(median,zip(*group))
        vals.append(dict(arm=arm,median_ns=ns,median_allocated=b,median_gc=gc,median_pause_ns=pa,
                         planned_bytes=p,paired_elapsed_wins=sum(v[0]<d[r,0][0] for r,v in enumerate(group))))
    rows.append(dict(shape=shape,heap=cap,ordinary=vals,race_behavior="exact; timing excluded"))
json.dump(rows,sys.stdout,indent=2)
print()
