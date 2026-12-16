#!/usr/bin/env python3
import sys
from pathlib import Path

def load(p):
    trials,ext4={},{}
    for line in Path(p).read_text().splitlines():
        if "MA4230 pair " in line:
            d=dict(x.split("=",1) for x in line.split("MA4230 pair ",1)[1].split())
            k=d["fixture"],int(d["layout"]),d["profile"],int(d["parsed_budget"])
            assert k not in trials
            x,y,z=(int(d[f]) for f in ("stored1","stored2","stored_total"))
            assert x+y==z
            trials[k]=(x,y,z)
        if "MA4230 physical " in line:
            d=dict(x.split("=",1) for x in line.split("MA4230 physical ",1)[1].split())
            k=d["fixture"],int(d["width"])
            assert k not in ext4
            ext4[k]=tuple(int(d[f]) for f in ("footer","parts","external","regular","blocks","files"))
    assert len(trials)==48 and len(ext4)==8
    return trials,ext4

normal=load(sys.argv[1]); race=load(sys.argv[2])
assert normal[0]==race[0]
# Background journal rows can have a different serialized time length.
# The allocated-block figure and all representation geometry must match.
assert {k:v[:3]+v[4:] for k,v in normal[1].items()}=={k:v[:3]+v[4:] for k,v in race[1].items()}
trials,ext4=normal
print("fixture client budget End64_bytes tail16_bytes saving")
for fixture,width,client,budget in sorted(trials):
    if width!=-64:
        continue
    x=trials[fixture,-64,client,budget][-1]
    y=trials[fixture,-80,client,budget][-1]
    print(fixture,client,budget,x,y,x-y)
    if client=="prefetch-off":
        assert -100<x-y<=0
    else:
        assert x>y
print("fixture End64_external tail16_external End64_ext4 tail16_ext4")
for fixture,width in sorted(ext4):
    if width!=-64:
        continue
    a,b=ext4[fixture,-64],ext4[fixture,-80]
    print(fixture,a[2],b[2],a[4],b[4])
if len(sys.argv)==4:
    old={}
    for l in Path(sys.argv[3]).read_text().splitlines():
        if "MA4222 pair " not in l:
            continue
        d=dict(x.split("=",1) for x in l.split("MA4222 pair ",1)[1].split())
        if d["first"]!="16384":
            continue
        k=d["fixture"],int(d["width"]),"1.4.2",int(d["parsed_cache"])
        assert k not in old
        old[k]=tuple(int(d[f]) for f in ("part1","part2","sum"))
    assert old=={k:v for k,v in trials.items() if k[2]=="1.4.2"}
    print("MA4222 cross-check: 16 older client rows exactly reproduced")
