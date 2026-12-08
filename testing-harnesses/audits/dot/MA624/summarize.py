from pathlib import Path
from statistics import median
import re,sys
print('pin\tdead\tlane\tarm\tmetric\tvalue\ttext\talias\tarm/text\tarm/alias')
for p in sorted(Path(sys.argv[1]).glob('pin-*.log')):
 s=p.read_text();assert s.endswith('PASS\n')
 rows=[dict(re.findall(r'(\w+)=(\w+)',l)) for l in s.splitlines() if 'MA624 dead=' in l]
 assert len(rows)==105
 for n in ('0','4096','16384'):
  for lane in ('walk','whole'):
   kinds=('text','alias','binary','hint') if lane=='walk' else ('text','alias','binary')
   for k in ('cpuNS','wallNS','allocB'):
    z={a:median(int(x[k]) for x in rows if x['dead']==n and x['lane']==lane and x['arm']==a) for a in kinds}
    for a in kinds[2:]:
     x,b,c=z[a],z['text'],z['alias']
     print(f'{p.stem}\t{n}\t{lane}\t{a}\t{k}\t{x}\t{b}\t{c}\t{x/b:.4f}\t{x/c:.4f}')
