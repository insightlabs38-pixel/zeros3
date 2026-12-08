from pathlib import Path
from statistics import median
import re,sys
print('pin\tn\tfull\tmetric\tbase\talias\tparent\tnative\talias/base\tnative/base\tnative/alias\tnative/parent')
for p in sorted(Path(sys.argv[1]).glob('pin-*')):
 vals={}
 for a in ('base','alias','parent','native'):
  t=(p/(a+'.log')).read_text()
  assert t.count('\nPASS\n')==1
  vals[a]=[dict(re.findall(r'(\w+)=(\w+)',l)) for l in t.splitlines() if 'MA616 n=' in l]
  assert len(vals[a])==32
 for n in ('256','4096'):
  for full in ('false','true'):
   for k in ('cpuNS','wallNS','allocB'):
    m={}
    for a,v in vals.items():
     z=[int(r[k]) for r in v if r['n']==n and r['full']==full and r['reps']=='4']
     assert len(z)==8
     m[a]=median(z)
    b,s,h,c=(m[a] for a in ('base','alias','parent','native'))
    print(f'{p.name}\t{n}\t{full}\t{k}\t{b:.0f}\t{s:.0f}\t{h:.0f}\t{c:.0f}\t{s/b:.4f}\t{c/b:.4f}\t{c/s:.4f}\t{c/h:.4f}')
