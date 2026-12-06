#!/usr/bin/env python3
"""Report independent-process paired medians and check every durable identity."""
from pathlib import Path
from collections import defaultdict
from statistics import median
import sys
logs=Path(sys.argv[1])
d=defaultdict(list); identities={}
for f in sorted(logs.glob("*.log")):
 if not f.name.startswith(("ram-","ext-","p2-")):
  continue
 ps="p2" if f.name.startswith("p2-") else "p4"
 fs,mode,_=f.stem.removeprefix("p2-").split("-")
 for line in f.read_text().splitlines():
  p=line.split()
  if line.startswith("BenchmarkMA178NativePublication/r") and len(p)==8:
   r=int(p[0].split("/")[1].split("-")[0][1:])
   d[ps,fs,mode,r].append((int(p[2]),int(p[4]),int(p[6])))
  elif len(p)==4 and p[1] in ("MA178INDEX","MA178PORTABLE"):
   k=(p[1],int(p[2]))
   identities.setdefault(k,set()).add(p[3])
for k,v in sorted(d.items()):
 assert len(v)==3,(k,v)
 print(*k,len(v),*(round(median(z)/u,5) for z,u in zip(zip(*v),[1e6,1e6,1])),sep="\t")
assert len(identities)==8 and all(len(v)==1 for v in identities.values()),identities
print("All paired index and portable digests match.")
