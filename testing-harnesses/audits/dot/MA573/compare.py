#!/usr/bin/env python3
from statistics import median
from pathlib import Path
import re,sys
q=Path(sys.argv[1]); arms={}
for a in ('base','native','alias'):
 raw=(q/(a+'.log')).read_text()
 assert raw.count('\nPASS\n')==2
 obs=[dict(re.findall(r'(\w+)=(\S+)',l)) for l in raw.splitlines() if 'MA562 discovery=region' in l]
 assert [int(x['trial']) for x in obs]==[0,1,0,1], obs
 arms[a]=obs
keys=('candidateHash','planHash','targets','encodes','changes')
assert len({tuple(x[k] for k in keys) for arm in arms.values() for x in arm})==1
print(*[(k,arms['base'][0][k]) for k in keys],sep='\t')
print('metric\tbase\tnative\talias\tnativeP0\tnativeP1\taliasP0\taliasP1')
for k in ('cpuNS','wallNS','rankNS','plannerAllocB','allocs'):
 vals=[[int(x[k]) for x in arm] for arm in arms.values()]
 per=[[median(a[:2]),median(a[2:])] for a in vals]
 print(k,*(median(a) for a in vals),*(round(a/b,5) for v in per[1:] for a,b in zip(v,per[0])),sep='\t')
