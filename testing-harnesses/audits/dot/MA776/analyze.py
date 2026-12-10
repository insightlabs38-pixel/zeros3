from pathlib import Path
import collections,re,statistics as st
p=Path(__file__).parent
m=collections.defaultdict(dict)
for x in (p/'raw/matrix.log').read_text().splitlines():
 if z:=re.search(r'MA(?:772|773|776) shape=(\w+) cp=(\w+) r=(\d+) mode=(\d+) cpu=(\d+) wall=(\d+) B=(\d+) N=(\d+)',x):
  sh,cp,r,f,*v=z.groups()
  m[sh,cp][int(r),int(f)]=[int(k) for k in v]
for (sh,cp),d in m.items():
 for mode in sorted({f for _,f in d}-{0}):
  if any((r,mode) not in d or (r,0) not in d for r in range(9)):continue
  print(sh,cp,mode,end=" ")
  for i,k in enumerate(("cpu","wall","B","N")):
   vals=[d[r,mode][i]/d[r,0][i] for r in range(9) if d[r,0][i]]
   if not vals:
    print(f"{k}=0 baseline (candidate {max(d[r,mode][i] for r in range(9))} max)",end=" ");continue
   print(f"{k}={st.median(vals):.4f} ({sum(x<1 for x in vals)}/9; {min(vals):.3f}..{max(vals):.3f})",end=" ")
  print()
