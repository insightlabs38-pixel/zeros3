from pathlib import Path
from statistics import median
import re,sys
print('pin_mode\tmetric\tbase\talias\tnative\talias/base\tnative/base\tnative/alias')
for p in sorted(Path(sys.argv[1]).glob('pin-*')):
 arms=[]
 for a in ('base','alias','native'):
  text=(p/(a+'.log')).read_text()
  assert text.count('\nPASS\n')==2
  rows=[dict((k,int(v)) for k,v in re.findall(r'(\w+)=(\d+)',l)) for l in text.splitlines() if 'MA609 mode=' in l]
  assert len(rows)==2 and all(r['marks']==96 and r['reads']==49152 and r['checks']==(393216 if p.name.endswith('retire') else 0) for r in rows)
  arms.append(rows)
 for k in ('cpuNS','wallNS','allocB'):
  b,a,c=(median(l[k] for l in rows) for rows in arms)
  print(f'{p.name}\t{k}\t{b:.0f}\t{a:.0f}\t{c:.0f}\t{a/b:.4f}\t{c/b:.4f}\t{c/a:.4f}')
