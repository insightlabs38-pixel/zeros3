from pathlib import Path
from statistics import median
import re,sys
print('pin\tshape\trules\treport_sha256\tmetric\tbase\talias\tnative\talias/base\tnative/base\tnative/alias')
reports={}
for p in sorted(Path(sys.argv[1]).glob('pin-*')):
 vals={}
 for a in ('base','alias','native'):
  t=(p/(a+'.log')).read_text()
  assert t.count('\nPASS\n')==1
  vals[a]=[dict(re.findall(r'(\w+)=(\w+)',l)) for l in t.splitlines() if 'MA620 shape=' in l]
  assert len(vals[a])==27
 for shape in ('ordinary','wide','dense'):
  rows={a:[r for r in v if r['shape']==shape] for a,v in vals.items()}
  assert all(len(v)==9 for v in rows.values())
  dig={r['report'] for v in rows.values() for r in v};assert len(dig)==1
  h=dig.pop()
  if shape in reports:assert reports[shape]==h
  reports[shape]=h
  rules=rows['base'][0]['rules']
  for k in ('cpuNS','wallNS','allocB'):
   b,s,c=(median(int(z[k]) for z in rows[a]) for a in ('base','alias','native'))
   print(f'{p.name}\t{shape}\t{rules}\t{h}\t{k}\t{b}\t{s}\t{c}\t{s/b:.4f}\t{c/b:.4f}\t{c/s:.4f}')
