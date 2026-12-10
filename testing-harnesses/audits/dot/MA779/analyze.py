from pathlib import Path
import re,collections,statistics as s
p=Path(__file__).parent
dims={};m=collections.defaultdict(dict)
for x in (p/'raw/matrix.log').read_text().splitlines():
 if z:=re.search(r'SIZE shape=(\w+) level=(-?\d+) band=(\d+) raw=(\d+) packaged=(\d+) encode_cpu=(\d+)',x):
  sh,level,band,raw,pack,enc=z.groups()
  dims[sh,level,band]=(int(pack)/int(raw),int(enc))
 if z:=re.search(r'MA(?:779|782) shape=(\w+) level=(-?\d+) band=(\d+) r=(\d+) decode=(\w+) cpu=(\d+) wall=(\d+)',x):
  sh,l,b,r,dec,c,w=z.groups()
  m[sh,l,b][int(r),dec]=(int(c),int(w))
for key,(ratio,enc) in dims.items():
 d=m[key]
 if len(d)!=14: continue
 cpu=[d[i,'true'][0]/d[i,'false'][0] for i in range(7)]
 wall=[d[i,'true'][1]/d[i,'false'][1] for i in range(7)]
 print(*key,f'size={ratio:.3f}',f'decode_cpu/reopen={s.median(cpu):.3f}',f'decode_wall/reopen={s.median(wall):.3f}',f'encode_cpu_us={enc}')
