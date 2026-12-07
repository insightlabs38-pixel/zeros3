from statistics import median
from collections import defaultdict
from pathlib import Path
import re,sys
folder=Path(sys.argv[1]); obs={}; ids={}
for a in ('base','native','alias'):
 rr=defaultdict(list); idd={};result=(folder/(a+'.log')).read_text()
 assert result.count('\nPASS\n')==2
 for l in result.splitlines():
  if ' MA583 base=' not in l:continue
  d=dict(re.findall(r'(\w+)=(\S+)',l))
  k=d['base'],d['plan'],int(d['n'])
  v=tuple(d[x] for x in ('sha','root','xdBytes','receipts','sources','chunkReads','sourceBytes'))
  assert idd.setdefault(k,v)==v,(a,k,v,idd[k])
  rr[k].append(d)
 assert len(rr)==24 and all(len(v)==2 for v in rr.values())
 obs[a]=rr;ids[a]=idd
assert ids['base']==ids['alias']==ids['native']
print('base\tplan\trangeB\tmetric\tbaseValue\tnativeValue\taliasValue\tnativeRelAlias0\tnativeRelAlias1')
for k in sorted(ids['base']):
 for m in ('cpuNS','wallNS','allocB','allocs'):
  a=[[int(x[m]) for x in obs[arm][k]] for arm in ('base','native','alias')]
  print(*k,m,*(round(median(v),1) for v in a),*(round(x/y,5) for x,y in zip(a[1],a[2])),sep='\t')
