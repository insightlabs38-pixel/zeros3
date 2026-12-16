#!/usr/bin/env python3
from pathlib import Path
import sys

def read(path):
    pairs,layout={},{}
    for l in Path(path).read_text().splitlines():
        if "MA4258 pair " in l:
            d=dict(f.split("=",1) for f in l.split("MA4258 pair ",1)[1].split())
            k=d["fixture"],int(d["layout"]),d["client"],int(d["budget"])
            assert k not in pairs
            pairs[k]=int(d["stored"]),int(d["chunks"])
        if "MA4258 physical " in l:
            d=dict(f.split("=",1) for f in l.split("MA4258 physical ",1)[1].split())
            k=d["fixture"],int(d["width"])
            assert k not in layout
            layout[k]=tuple(int(d[f]) for f in ("footer","parts","external","blocks","files"))
    assert len(pairs)==48 and len(layout)==6
    return pairs,layout

a,b=map(read,sys.argv[1:])
assert a==b
pairs,layout=a
print("fixture client budget End64_B/chunks Tail16_B/chunks Joint_B/chunks")
for file,width,client,budget in sorted(pairs):
    if width==-64:
        print(file,client,budget,*(f"{p[0]}/{p[1]}" for p in [pairs[file,k,client,budget] for k in (-64,-80,-96)]))
print("fixture End64_external/ext4 Tail16_external/ext4 Joint_external/ext4")
for f,w in sorted(layout):
    if w==-64:
        print(f,*(f"{p[2]}/{p[3]}" for p in [layout[f,key] for key in (-64,-80,-96)]))
