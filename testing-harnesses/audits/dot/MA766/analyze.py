from pathlib import Path
import collections,re,statistics as st
p=Path(__file__).parent
m=collections.defaultdict(dict)
for x in (p/'raw/matrix.log').read_text().splitlines():
 if z:=re.search(r'MA766 paged=(\w+) lane=(\w+) r=(\d+) fast=(\w+) cpu=(\d+) wall=(\d+) B=(\d+) N=(\d+)',x):
  p0,l,r,f,*v=z.groups()
  m[p0,l][int(r),f]=[int(k) for k in v]
for (p0,l),d in m.items():
 print(p0,l,end=" ")
 for i,k in enumerate(("cpu","wall","B","N")):
  vals=[d[r,"true"][i]/d[r,"false"][i] for r in range(9)]
  print(f"{k}={st.median(vals):.3f} ({sum(x<1 for x in vals)}/9; {min(vals):.3f}..{max(vals):.3f})",end=" ")
 print()
