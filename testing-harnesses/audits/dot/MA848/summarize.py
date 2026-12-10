from collections import defaultdict
from pathlib import Path
from statistics import median
import re
rows=defaultdict(dict)
for line in (Path(__file__).parent/'raw'/'oracle.log').read_text().splitlines():
 if 'MA848 ' not in line: continue
 s=line.split('MA848 ',1)[1].split()
 k=s.pop(0)
 p={a:int(b) if b.isdecimal() else b for a,b in (x.split('=') for x in s)}
 rows[k,p['budget']][p['r'],p['arm']]=p
assert len(rows)==6
for k,x in rows.items():
 assert len(x)==10
 print(k)
 for col in ('hits','logical','cpu','wall','B','N','retained_peak'):
  a,b=[x[i,'whole'][col] for i in range(5)],[x[i,'compact'][col] for i in range(5)]
  factor=(f'{median(bj/aj for aj,bj in zip(a,b)):.3f}' if all(a) else '-')
  print(col,median(a),median(b),factor,sum(v<u for u,v in zip(a,b)))
