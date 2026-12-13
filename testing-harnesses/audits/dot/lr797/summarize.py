from pathlib import Path
from statistics import median
import re,json,sys
d=Path(sys.argv[1])
output={}
for lane in ("MA2694_CURL","MA2694_CMAKE","MA2688_CMAKE"):
 m=[]
 for i in range(7):
  a={}
  for n in ("w8","w10","w12"):
   s=(d/f"{lane}-{i}-{n}.log").read_text()
   r=re.findall(r"^Benchmark\S+\s+\d+\s+([0-9.]+) ns/op\s+(\d+) B/op",s,re.M)
   assert len(r)==1,(lane,i,n,r)
   a[n]=dict(ns=float(r[0][0]),bytes=int(r[0][1]))
  m.append(a)
 output[lane]=dict(pairs=m,ratio={n:median(v[n]["ns"]/v["w8"]["ns"] for v in m) for n in ("w10","w12")},wins={n:sum(v[n]["ns"]<v["w8"]["ns"] for v in m) for n in ("w10","w12")})
print(json.dumps(output,indent=2))
