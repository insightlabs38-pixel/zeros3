from pathlib import Path
import re
import sys
from statistics import median
folder=Path(sys.argv[1])
d={}
for path in sorted(folder.glob("*.*.*.log")):
    family,mode,rd,_=path.name.split(".")
    s=path.read_text()
    m=re.search(r" LR338 (mode=.*)$",s,re.M)
    if not m or not s.rstrip().endswith("PASS"):
        raise ValueError(f"no exact receipt {path}")
    row=dict(x.split("=") for x in m[1].split())
    if row["exact"]!="true":
        raise ValueError(f"not exact {path}")
    d[(family,mode,int(rd))]=row

keys="deltas before after signed50us post50us optimize_ns".split()
def values(family,mode,k):
    return [int(d[family,mode,i][k]) for i in (1,2)]
def ext(f,m,k):
    v=values(f,m,k)
    return f"{min(v)}..{max(v)}"
print("family\tmode"+"".join("\t"+k for k in keys)+"\tplan_repeats_equal\tretention_floor_met")
for family,floor in (("typebox",409600),("vuecore",393216)):
    for mode in ("replan","read","survivor","both"):
        vals=[ext(family,mode,k) for k in keys]
        exact=d[(family,mode,1)]["graph"]==d[(family,mode,2)]["graph"]
        print(family,mode,*vals,exact,max(values(family,mode,"after"))<=floor,sep="\t")
    for k in ("signed50us","post50us"):
        print("# TypeBox reductions only if both timings beat both archive replicates" if family=="typebox" else "# Vue first-read trade",k,
              *[(m,max(values(family,m,k))<min(values(family,"replan",k))) for m in ("read","survivor","both")])
