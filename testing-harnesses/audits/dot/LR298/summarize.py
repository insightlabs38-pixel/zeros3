from pathlib import Path
from statistics import median
import re,sys
print('pin\tobjects\tkind\treads\tpack_count\tactive_logical\tactive_allocated\tcpu_ns\tcpu/loose\tcpu/arrival\tallocB\talloc/loose')
for p in sorted(Path(sys.argv[1]).glob('pin-*.log')):
 t=p.read_text();assert t.count('\nPASS\n')==1
 rs=[dict(re.findall(r'(\w+)=(\w+)',l.split('LR298 ',1)[1])) for l in t.splitlines() if 'LR298 n=' in l]
 assert len(rs)==18
 for n in ('512','4096'):
  trials={}
  for a in ('loose','arrival','stripe'):
   r=[d for d in rs if d['kind']==a and d['n']==n];assert len(r)==3
   assert all(int(d['reads'])==8*int(n) for d in r)
   cpu,alloc=tuple(median(int(x[k]) for x in r) for k in ('cpuNS','allocB'))
   z=r[0]
   size,disk=(z['looseLogical'],z['looseAllocated']) if a=='loose' else (z['packedLogical'],z['packedAllocated'])
   trials[a]=(z['reads'],z['manifestPacks'],size,disk,cpu,alloc)
  for a,(reads,count,size,disk,cpu,alloc) in trials.items():
   print(f'{p.stem}\t{n}\t{a}\t{reads}\t{count}\t{size}\t{disk}\t{cpu}\t{cpu/trials["loose"][4]:.4f}\t{cpu/trials["arrival"][4]:.4f}\t{alloc}\t{alloc/trials["loose"][5]:.4f}')
