"""Reproduce gap and one-swap results from actual sealed-pack receipts."""
from collections import defaultdict
from fractions import Fraction
from pathlib import Path
import re

packs,rows=defaultdict(list),[]
for line in Path(__file__).with_name("raw").joinpath("native.log").read_text().splitlines():
    match=re.search(r"LR535 (row|pack) ",line)
    if not match:
        continue
    r={k:int(v) for k,v in re.findall(r"(\w+)=(\d+)",line[match.end():])}
    if match[1]=="pack":
        packs[r["lane"]].append((r["size"],r["net"],r["live"]))
    else:
        rows.append(r)

for r in rows:
    budget=r["budget"]
    ps=sorted(packs[r["lane"]],key=lambda p:(-Fraction(p[1],p[0]),-p[1]))
    chosen=[];remaining=[]
    cost=gain=0
    for size,value,live in ps:
        if size<=budget-cost:
            chosen.append((size,value,live));cost+=size;gain+=value
        else:
            remaining.append((size,value,live))
    assert gain==r["density"]
    swap=max([r["bounded"]]+[gain-old_value+new_value
        for old_size,old_value,_ in chosen
        for new_size,new_value,_ in remaining
        if cost-old_size+new_size<=budget])
    assert swap<=r["oracle"]
    print(r["lane"],r["budget_pct"],r["density"],r["bounded"],swap,r["oracle"])
