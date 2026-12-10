from pathlib import Path
import collections,re,statistics as st,sys
path=Path(sys.argv[1]) if len(sys.argv)>1 else Path(__file__).parent/'raw/matrix.log'
m=collections.defaultdict(dict)
for x in path.read_text().splitlines():
 if z:=re.search(r'MA[0-9]+ shape=(\S+) cp=(\w+) r=(\d+) mode=(\d+) cpu=(\d+) wall=(\d+) B=(\d+) N=(\d+)',x):
  sh,cp,r,f,*v=z.groups()
  m[sh,cp][int(r),int(f)]=[int(k) for k in v]
for (sh,cp),d in m.items():
 for mode in sorted({f for _,f in d}-{0}):
  rr=sorted({r for r,f in d if f==0 and (r,mode) in d})
  if not rr:continue
  print(sh,cp,mode,end=" ")
  for i,k in enumerate(("cpu","wall","B","N")):
   vals=[d[r,mode][i]/max(1,d[r,0][i]) for r in rr]
   print(f"{k}={st.median(vals):.4f} ({sum(x<1 for x in vals)}/{len(vals)}; {min(vals):.3f}..{max(vals):.3f})",end=" ")
  print()
