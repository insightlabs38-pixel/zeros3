from pathlib import Path
import collections,re,statistics as st,sys
p=Path(__file__).parent
m=collections.defaultdict(dict)
for x in (p/'raw'/('matrix-first.log' if '--first' in sys.argv else 'matrix.log')).read_text().splitlines():
 if z:=re.search(r'MA775 shape=(\w+) r=(\d+) fast=(\w+) cpu=(\d+) wall=(\d+) B=(\d+) N=(\d+)',x):
  l,r,f,*v=z.groups()
  m[l][int(r),f]=[int(k) for k in v]
for l,d in m.items():
 print(l,end=" ")
 for i,k in enumerate(("cpu","wall","B","N")):
  vals=[d[r,"true"][i]/d[r,"false"][i] for r in range(9)]
  print(f"{k}={st.median(vals):.3f} ({sum(x<1 for x in vals)}/9; {min(vals):.3f}..{max(vals):.3f})",end=" ")
 print()
