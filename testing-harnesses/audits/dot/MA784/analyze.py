from pathlib import Path
import re,collections,statistics as s
p=Path(__file__).parent
dims={};m=collections.defaultdict(dict)
for x in (p/'raw/matrix.log').read_text().splitlines():
 if z:=re.search(r'SIZE shape=(\w+) level=(-?\d+) band=(\d+) raw=(\d+) packaged=(\d+) encode_cpu=(\d+)',x):
  sh,l,band,raw,pack,_=z.groups()
  dims[sh,l,band]=int(pack)/int(raw)
 if z:=re.search(r'MA784 shape=(\w+) level=(\d+) band=(\d+) r=(\d+) mode=(\d+) cpu=(\d+) wall=(\d+)',x):
  sh,l,b,r,md,c,w=z.groups();m[sh,l,b][int(r),int(md)]=int(c)
for k,d in m.items():
 if len(d)!=28:continue
 print(k, f'size={dims[k]:.3f}',*(str(md)+':'+f"{s.median(d[i,md]/d[i,0] for i in range(7)):.3f}" for md in (1,2,3)))
