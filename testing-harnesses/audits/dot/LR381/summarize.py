from pathlib import Path
from statistics import median
import re
for f in ('git-ofs','libarchive-ofs','git-ref','libarchive-ref','sha256-ofs'):
 rmax=1 if f=='sha256-ofs' else 7
 v={}
 ids=set()
 for r in range(rmax):
  for m in range(4):
   s=(Path(__file__).parent/'raw'/f'{f}-{r}-{m}.log').read_text()
   n,a,i,d,*ms=re.search(r'MA841 fixture=(\S+) mode=(\d+) rep=([a-f0-9]+) descs=(\d+) cpu=(\d+) wall=(\d+) B=(\d+) N=(\d+) req=(\d+) R=(\d+) backing=(\d+) F=(\d+) hits=(\d+)',s).groups()
   assert n==f and int(a)==m and '\nPASS\n' in s
   ids.add((i,d))
   v[r,m]=list(map(int,ms))
 assert len(ids)==1
 print(f,*next(iter(ids)))
 for m in range(1,4):
  print(m, 'paired CPU/wall/B/N, backing calls/bytes', [round(median(v[r,m][k]/v[r,0][k] for r in range(rmax)),3) for k in (0,1,2,3,6,7)],'CPU wins',sum(v[r,m][0]<v[r,0][0] for r in range(rmax)),'/',rmax)
