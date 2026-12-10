from collections import defaultdict
from pathlib import Path
from statistics import median

def show(path,prefix):
 rows=defaultdict(dict)
 for line in path.read_text().splitlines():
  if prefix+' ' not in line:continue
  s=line.split(prefix+' ',1)[1].split()
  k=s.pop(0)
  p={a:int(b) if b.isdecimal() else b for a,b in (x.split('=') for x in s)}
  rows[k,p['budget']][p['r'],p['arm']]=p
 assert len(rows)==6
 for k,x in rows.items():
  assert len(x)==15
  print(*k)
  for col in ('hits','logical','cpu','wall','B','N','retained_peak'):
   a=[x[i,'whole'][col] for i in range(5)]
   b=[x[i,'compact'][col] for i in range(5)]
   d=[x[i,'sized'][col] for i in range(5)]
   print(f'{col:14}',*[median(z) for z in (a,b,d)],
         f'sized/compact={median(dj/bj for dj,bj in zip(d,b)):.3f}' if all(b) else '-',
         f'sized/whole={median(dj/aj for dj,aj in zip(d,a)):.3f}' if all(a) else '-')
if __name__=='__main__':show(Path(__file__).parent/'raw'/'oracle.log','MA849')
