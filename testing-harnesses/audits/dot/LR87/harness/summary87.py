#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys

rows=defaultdict(list)
seq=defaultdict(set)
for ln in Path(sys.argv[1]).read_text().splitlines():
    if not ln.startswith("FDS87\t"):continue
    _,width,shape,workers,block,window,policy,opens,peak,wall,exact=ln.split("\t")
    assert int(peak)<=int(workers)*(1 if policy=="one" else int(policy[-1]))
    seq[width,shape].add(exact)
    rows[width,shape,workers,block,window,policy].append((int(opens),int(peak),int(wall)))
assert len(rows)==210 and all(len(v)==2 for v in rows.values())
assert len(seq)==14 and all(len(v)==1 for v in seq.values())
for key,values in sorted(rows.items()):
    print(*key, *(str(min(x))+".."+str(max(x)) for x in zip(*values)),sep="\t")
