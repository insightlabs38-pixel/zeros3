from pathlib import Path
from statistics import median
import re,sys
print('pin\tn\tdisk\tarm\tmetric\tvalue\tbase\talias\tarm_over_base\tarm_over_alias')
for p in sorted(Path(sys.argv[1]).glob('pin-*')):
 allv={}
 for a in ['base','alias','typed','fuse','both']:
  text=(p/(a+'.log')).read_text()
  assert text.count('\nPASS\n')==1
  allv[a]=[dict(re.findall(r'(\w+)=(\w+)',line)) for line in text.splitlines() if 'MA614 n=' in line]
  assert len(allv[a])==20
 for n in ('256','4096'):
  for disk in ('false','true'):
   for k in ('cpuNS','wallNS','allocB','convertCPU','convertAlloc'):
    vals={a:median(int(row[k]) for row in rs if row['n']==n and row['disk']==disk) for a,rs in allv.items()}
    b,c=vals['base'],vals['alias']
    for a in ('typed','fuse','both'):
     x=vals[a]
     print(f'{p.name}\t{n}\t{disk}\t{a}\t{k}\t{x}\t{b}\t{c}\t{x/b if b else 0:.4f}\t{x/c if c else 0:.4f}')
