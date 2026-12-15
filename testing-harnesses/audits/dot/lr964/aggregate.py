"""Require identical native byte counts in both build modes."""
from collections import defaultdict
import json
from pathlib import Path
import re

root=Path(__file__).resolve().parent
def read(mode):
    found={}
    for line in (root/"raw"/f"{mode}.log").read_text().splitlines():
        m=re.search(r"LR964 exact: (\S+) dtype=(\S+) window=(\d+) stored=\[([\d ]+)\] touched=\[([\d ]+)\]",line)
        if not m:continue
        key=(m[1],m[2],int(m[3]))
        assert key not in found
        found[key]=[list(map(int,m[k].split())) for k in (4,5)]
    assert len(found)==30
    return found

native=read("focus")
assert native==read("race")
size_masks=defaultdict(list)
for (name,dtype,window),counts in native.items():
    assert dtype=="BF16" and all(len(v)==5 for v in counts)
    if name=="uniform-control":
        assert all(v[0]==v[4] for v in counts)
        continue
    assert counts[0][0]>counts[0][4]
    size_masks[window].append((name,counts))
result={}
for w,rows in size_masks.items():
    layers={}
    assert len(rows)==9
    for i,label in enumerate(["stored","range_touched"]):
        layers[label] = {mode:sum(v[i][k] for _,v in rows) for k,mode in enumerate(
            ["independent_pack","exponent_only","exponent_and_tail","byte_lanes","guarded"])}
    layers["tensor_storage_savings_pct"]={n:round(100*(1-v[0][4]/v[0][0]),4) for n,v in rows}
    result[w]=layers
print(json.dumps(result,indent=2,sort_keys=True))
