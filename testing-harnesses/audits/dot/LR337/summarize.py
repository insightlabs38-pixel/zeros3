import csv
from pathlib import Path
import re
from statistics import median
import sys
folder=Path(sys.argv[1])
rows={}
fields="keys versions deltas before disposable files signed50us signed95us pruned pack_writes survivors_delta after disposable_after files_after post50us post95us".split()
w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
w.writerow(["family","mode","round",*fields,"graph"])
for path in sorted(folder.glob("*.*.*.log")):
    family,mode,round_,_=path.name.split(".")
    source=path.read_text()
    m=re.search(r" LR337 (mode=.*)$",source,re.M)
    if not m or not source.rstrip().endswith("PASS"):
        raise ValueError(f"missing pass receipt {path}")
    d=dict(x.split("=") for x in m[1].split())
    if d["exact"]!="true": raise ValueError(f"bad payload {path}")
    rows[(family,mode,int(round_))]=d
    w.writerow([family,mode,round_,*(d[k] for k in fields),d["graph"]])
for family in ["typebox","vuecore","spdx"]:
    for rep in (1,2):
        a=rows[(family,"stock",rep)]
        b=rows[(family,"layout",rep)]
        c=rows[(family,"replan",rep)]
        assert a["graph"]==b["graph"],(family,rep)
        assert all(len({r[k] for r in (a,b,c)})==1 for k in ("keys","versions","pruned"))
