#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys
root=Path(sys.argv[1])
print("cache\tlane\tnqueries\tncohorts\tgets\tbytes\tprefetch_pages\tpage_misses")
qref=None
net={}
for cap,pat in (("64","logs/native-*.log"),("2","constrained/native-*.log"),("union","union-results/*.log")):
 for f in sorted(root.glob(pat)):
  lines=f.read_text().splitlines()
  if not lines or lines[-1]!="PASS":continue
  q=[l for l in lines if l.startswith("Q80\t")]
  if qref is None:qref=q
  assert qref==q,(pat,f,len(q))
  n=[l.split("\t") for l in lines if l.startswith("NET80\t")]
  lab=n[0][1]
  c=f.name.split("-",1)[0] if cap=="union" else cap
  assert (len(q),len(n))==(360,30)
  ev=(len(q),len(n),*(sum(int(x[j]) for x in n) for j in (4,5,6,8)))
  print(c,lab,*ev,sep="\t")
  net[c,lab]={(x[2],int(x[3])):tuple(map(int,x[4:])) for x in n}
print("cohort_cache\tlane\tobject\trequested\tdelta_gets\tdelta_bytes")
for (c,label),cohorts in sorted(net.items()):
 base=net.get((c,"stock")) or (net.get(("64","stock")) if c=="128" else None)
 if base is None or label=="stock":continue
 for (name,span),(g,b,*_) in sorted(cohorts.items()):
  g0,b0,*_=base[name,span]
  if g!=g0 or b!=b0:print(c,label,name,span,g-g0,b-b0,sep="\t")
p=root/"logs/shaped-v2.tsv"
if p.exists():
 d=defaultdict(dict)
 for l in p.read_text().splitlines()[2:]:
  t,sh,P,rep,lane,*ms=l.split("\t")
  d[t,sh,P,lane][rep]=(int(ms[0]),int(ms[1]),int(ms[2]),float(ms[3]))
 print("timing\tshape\tparallel\tlane\tnqueries\tgets\tbytes\tlogical_checks\tms_median\tpaired_ms_ratio_vs_fixed")
 for (t,sh,P,lane),rows in sorted(d.items()):
  if len(rows)!=6:continue
  ref=d[t,sh,P,"fixed"]
  if len(ref)!=6:continue
  g,b,n,ms=zip(*rows.values())
  print(t,sh,P,lane,len(g),sum(g),sum(b),sum(n),round(median(ms),4),
        round(median(x[-1]/ref[k][-1] for k,x in rows.items()),4),sep="\t")
