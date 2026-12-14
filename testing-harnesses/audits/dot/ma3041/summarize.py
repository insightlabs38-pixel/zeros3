from collections import defaultdict
from pathlib import Path
from statistics import median
import json,re,sys
d=defaultdict(lambda:defaultdict(list));charge={}
for text in Path(sys.argv[1]).read_text().splitlines():
 m=re.search(r'MA3041 sample shape=(\S+) round=(\d+) arm=(\d+) (.*)',text)
 if m:
  shape,round_id,arm,stats=m.groups()
  d[shape][int(round_id)].append((int(arm),{k:int(v) for k,v in (x.split('=') for x in stats.split())}))
 m=re.search(r'MA3041 shape=(\S+) rows=(\d+) charge_stock=(\d+) charge_flat=(\d+)',text)
 if m:
  key,n,a,b=m.groups();charge[key]={"rows":int(n),"stock":int(a),"flat":int(b)}
out={}
assert len(d)==6 and set(d)==set(charge)
for key,rounds in d.items():
 out[key]={"charge":charge[key],"ratios":{}}
 assert len(rounds)==7
 for f in ('alloc','buildcpu','lookupcpu','lookupwall'):
  xs=[];aa=[]
  for v in rounds.values():
   x=[row[f] for a,row in v if a==0];y=[row[f] for a,row in v if a==1]
   assert len(x)==2 and len(y)==1 and len({row["proof"] for a,row in v})==1
   xs.append(y[0]/median(x));aa.append(x[0]/x[1])
  out[key]["ratios"][f]={"paired":median(xs),"a_a":median(aa),"wins":sum(x<1 for x in xs)}
passed=all(v["charge"]["flat"]<=0.8*v["charge"]["stock"] and v["ratios"]["lookupcpu"]["paired"]<=1.05 for v in out.values())
print(json.dumps({"passed":passed,"threshold_lookup_cpu":1.05,"shapes":out},indent=2,sort_keys=True))
