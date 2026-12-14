from pathlib import Path
from statistics import median
from collections import defaultdict
import sys,json,re
rows=defaultdict(lambda:defaultdict(list))
for line in Path(sys.argv[1]).read_text().splitlines():
 m=re.search(r"source=(\S+) window=(\w+) coding=(\w+) pair=(\d+) reuse=(\w+) resets=(\d+) cpu=(\d+) wall=(\d+) alloc=(\d+)",line)
 if m:
  src,window,coding,pair,reuse,resets,*data=m.groups()
  rows[(src,window,coding)][pair].append((reuse=="true",int(resets),tuple(map(int,data))))
assert len(rows)==8
out={}
for x,r in sorted(rows.items()):
 assert len(r)==6
 a={}
 for i,k in enumerate(("cpu","wall","allocation")):
  vals=[];aa=[]
  for v in r.values():
   s=[d[i] for z,n,d in v if not z];b=[d[i] for z,n,d in v if z]
   assert len(s)==2 and len(b)==1 and len({n for z,n,d in v})==1
   vals.append(b[0]/median(s));aa.append(max(s)/min(s))
  a[k]={"paired_median":median(vals),"lower_pairs":sum(t<1 for t in vals),"aa_spread":median(aa)}
 out["/".join(x)]=a
print(json.dumps(out,indent=2,sort_keys=True))
