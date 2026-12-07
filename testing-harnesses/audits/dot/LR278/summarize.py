#!/usr/bin/env python3
from collections import defaultdict
from statistics import median
from pathlib import Path
import re,sys
rows={}
identities=[]
root=Path(sys.argv[1])
for path in sorted(root.glob('pin-*.log')):
 raw=path.read_text()
 assert '\nPASS\n' in raw
 ids={}; out=defaultdict(dict)
 for s in raw.splitlines():
  if 'LR278 file=' not in s:continue
  m=dict(re.findall(r'(\w+)=(\S+)',s))
  if 'input' in m:ids[m['file']]=(m['input'],m['root'],m['sourceB']); continue
  f,sh,n=m['file'],m['shape'],int(m['n'])
  key=m['mode'],int(m['round'])
  assert key not in out[f,sh,n] and int(m['exact'])==n
  out[f,sh,n][key]=m
 assert len(ids)==3 and len(out)==24
 assert all(set(rs)=={(m,n) for m in ('windows','whole','alias') for n in range(4)} for rs in out.values())
 rows[path.stem]=out;identities.append(ids)
assert len(rows)==2 and identities[0]==identities[1]
print('pin\tfile\tshape\tbatch\tmetric\twindows\twhole\talias\twholeMedianPerRound\taliasMedianPerRound\twholeWins')
for pin,d in rows.items():
 for cell,rr in sorted(d.items()):
  for metric in ('cpuNS','wallNS','allocB','allocs'):
   p={m:[int(rr[m,i][metric]) for i in range(4)] for m in ('windows','whole','alias')}
   ratios={m:median(y/x for x,y in zip(p['windows'],p[m])) for m in ('whole','alias')}
   print(pin,*cell,metric,*(median(p[m]) for m in ('windows','whole','alias')),*(round(ratios[m],5) for m in ('whole','alias')),sum(x<y for x,y in zip(p['whole'],p['windows'])),sep='\t')
