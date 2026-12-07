from statistics import median
from pathlib import Path
import re,sys
d=Path(sys.argv[1]); arms={}
for k in ['base','native','alias']:
 s=(d/(k+'.log')).read_text()
 assert s.count('\nPASS\n')==3
 a=[dict(re.findall(r'(\w+)=(\S+)',l)) for l in s.splitlines() if 'MA562 discovery=region' in l]
 assert [int(x['trial']) for x in a]==[0,1,0,1,0,1]
 arms[k]=a
keys=('candidateHash','planHash','targets','encodes','changes')
assert len({tuple(x[k] for k in keys) for arm in arms.values() for x in arm})==1
print(*[(k,arms['base'][0][k]) for k in keys],sep='\t')
print('metric\ttrial\tbase\tnative\talias\tnativeRelAlias')
for key in ['cpuNS','wallNS','rankNS','plannerAllocB','allocs']:
 for j in range(2):
  av=[median(int(x[key]) for x in a[j::2]) for a in arms.values()]
  print(key,j,*av,round(av[1]/av[2],5),sep='\t')
