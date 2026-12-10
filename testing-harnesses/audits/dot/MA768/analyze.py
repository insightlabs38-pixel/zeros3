from pathlib import Path
import collections,re,statistics as st
p=Path(__file__).parent
m=collections.defaultdict(dict)
for x in (p/'raw/matrix.log').read_text().splitlines():
 if z:=re.search(r'MA768 shape=(\w+) r=(\d+) mode=(\d+) cpu=(\d+) wall=(\d+) B=(\d+) N=(\d+)',x):
  sh,r,f,*v=z.groups()
  m[sh][int(r),int(f)]=[int(k) for k in v]
for sh,d in m.items():
 if len(d)!=36:
  print(sh,"incomplete",len(d));continue
 for mode in sorted({f for _,f in d}-{0}):
  print(sh,mode,end=" ")
  for i,k in enumerate(("cpu","wall","B","N")):
   vals=[d[r,mode][i]/d[r,0][i] for r in range(9)]
   print(f"{k}={st.median(vals):.4f} ({sum(x<1 for x in vals)}/9; {min(vals):.3f}..{max(vals):.3f})",end=" ")
  print()
