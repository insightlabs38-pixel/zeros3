from pathlib import Path
import collections,re,statistics as st
p=Path(__file__).parent
m=collections.defaultdict(dict)
for x in (p/'raw/matrix.log').read_text().splitlines():
 if z:=re.search(r'MA769 paged=(\w+) lane=(\w+) r=(\d+) mode=(\d+) cpu=(\d+) wall=(\d+) B=(\d+) N=(\d+)',x):
  pg,l,r,f,*v=z.groups()
  m[pg,l][int(r),int(f)]=[int(k) for k in v]
for (pg,l),d in m.items():
 for mode in sorted({f for _,f in d}-{0}):
  print(pg,l,mode,end=" ")
  for i,k in enumerate(("cpu","wall","B","N")):
   vals=[d[r,mode][i]/d[r,0][i] for r in range(9)]
   print(f"{k}={st.median(vals):.3f} ({sum(x<1 for x in vals)}/9; {min(vals):.3f}..{max(vals):.3f})",end=" ")
  print()
