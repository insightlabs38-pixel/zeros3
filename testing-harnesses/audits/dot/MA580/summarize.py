from collections import defaultdict
from statistics import median
from pathlib import Path
import re,sys
p=Path(sys.argv[1]);identity={}; allobs={}
for arm in ('base','native','alias'):
 obs=defaultdict(lambda:defaultdict(list)); identities=defaultdict(lambda:defaultdict(list)); r=0
 for l in (p/(arm+'.log')).read_text().splitlines():
  if l=='PASS': r+=1
  if 'MA580 cell=' not in l: continue
  d=dict(re.findall(r'(\w+)=(\S+)',l)); f=d['cell']
  assert int(d['cycle'])==len(obs[r][f])
  obs[r][f].append(d)
  identities[r][f].append(tuple(int(d[k]) for k in ('roots',)))
 assert r==2 and len(obs[0])==4 and identities[0]==identities[1]
 assert all(len(q)==6 for v in obs.values() for q in v.values())
 allobs[arm]=obs;identity[arm]=identities[0]
assert identity['base']==identity['native']==identity['alias']
print('family\tmetric\tbase\tnative\talias\tnativeP0\tnativeP1\taliasP0\taliasP1')
for f in sorted(identity['base']):
 for k in ('physicalRootsB','graphBytes','cpuNS','allocB','allocs'):
  a=[[median(int(r[k]) for r in allobs[arm][j][f]) for j in (0,1)] for arm in ('base','native','alias')]
  print(f,k,*(median(x) for x in a),*(round(x/y,5) if y else ('0/0' if not x else 'x/0') for v in a[1:] for x,y in zip(v,a[0])),sep='\t')
