from collections import defaultdict
from statistics import median
from pathlib import Path
import re,sys
p=Path(sys.argv[1]); data=defaultdict(list); identity={}
for f in sorted(p.glob('pin-*.log')):
 pin=f.stem.split('-')[-1]
 s=f.read_text()
 assert '\nPASS\n' in s, f
 for l in s.splitlines():
  if ' LR286 file=' not in l:continue
  d=dict(re.findall(r'(\w+)=(\S+)',l)); name=d['file']
  if 'input' in d:
   ids=tuple(d[k] for k in ('input','root','wireB','members','borrowedB'))
   assert identity.setdefault(name,ids)==ids
  else:
   key=(pin,name,int(d['n']))
   assert int(d['cycle'])==len(data[key])
   data[key].append(d)
assert len(data)==24 and all(len(a)==4 for a in data.values())
print('pin\tfile\tinstances\tparseCPU_ns\tparseAllocatedB\tperCopyRetainedB\tshapeB\tfullBorrowedB\tconservativeChargedB\twireBytes\tmemberN\tinputSHA\trootID')
for (pin,name,n),a in sorted(data.items()):
 if n==0:continue
 g=lambda k: median(int(x[k]) for x in a)
 b=median(int(x['retainedDeltaB']) for x in data[(pin,name,0)])
 ret=max(0,round((g('retainedDeltaB')-b)/n))
 ids=identity[name]
 print(pin,name,n,round(g('cpuNS')/n),round(g('allocatedB')/n),ret,round(g('modeledShapeB')),ids[-1],ret+int(ids[-1]),*ids[2:4],*ids[:2],sep='\t')
