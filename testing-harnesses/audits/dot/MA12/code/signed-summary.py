import sys
import re
from collections import defaultdict
from statistics import median
from pathlib import Path

d=defaultdict(dict)
for row in Path(sys.argv[1]).read_text().splitlines():
    if m:=re.fullmatch(r"pair=(\d+) version=(base|combined)",row):
        pair,version=m.groups()
    if m:=re.search(r"\bSIGNED (\S+) n=(\d+) ns=([0-9.]+)",row):
        name,ops,ns=m.groups()
        assert ops=="768"
        d[name,version][int(pair)]=float(ns)
assert len(d)==6
print("fixture\tbase_ns\tstack_ns\tpaired_pct\tmin_pct\tmax_pct")
for name in sorted({k[0] for k in d}):
    b,c=[d[name,k] for k in ("base","combined")]
    assert len(b)==len(c)==5
    diffs=[100*(c[i]/b[i]-1) for i in b]
    print(f"{name}\t{median(b.values()):.1f}\t{median(c.values()):.1f}\t{median(diffs):.1f}\t{min(diffs):.1f}\t{max(diffs):.1f}")
