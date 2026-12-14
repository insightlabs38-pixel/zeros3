from collections import defaultdict
from statistics import median
from pathlib import Path
import json,re,sys
d=defaultdict(lambda:defaultdict(list))
for l in Path(sys.argv[1]).read_text().splitlines():
 m=re.search(r'shape=(\S+) pair=(\d+) arm=(\d+) cpu=(\d+) wall=(\d+) alloc=(\d+) common=(\d+)',l)
 if m:
  k,p,a,*v=m.groups();d[k][p].append((int(a),*[int(x) for x in v]))
out={}
assert len(d)==5 and all(len(x)==6 for x in d.values())
for k,rs in sorted(d.items()):
 out[k]={}
 for arm in (1,2):
  st={}
  for i,f in enumerate(("cpu","wall","allocation"),1):
   vals=[];aa=[];diff=[]
   for seq in rs.values():
    a=[v[i] for v in seq if v[0]==0];b=[v[i] for v in seq if v[0]==arm]
    assert len(a)==2 and len(b)==1
    m=median(a); vals.append(b[0]/m); aa.append(max(a)/min(a)); diff.append(m-b[0])
   st[f]={"paired_median":median(vals),"lower_pairs":sum(x<1 for x in vals),"aa_spread":median(aa),"median_units_saved_per_10_builds":median(diff)}
  out[k][str(arm)]=st
print(json.dumps(out,indent=2,sort_keys=True))
