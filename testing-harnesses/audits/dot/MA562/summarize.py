#!/usr/bin/env python3
from pathlib import Path
from statistics import median
from collections import defaultdict
import re,sys
root=Path(sys.argv[1]); results={}
for arm in ('base','native'):
 d=defaultdict(list)
 raw=(root/f'{arm}.planner.log').read_text()
 assert '\nPASS\n' in raw
 for s in raw.splitlines():
  if 'MA562 discovery=' not in s:continue
  v=dict(re.findall(r'(\w+)=(\S+)',s))
  d[v['discovery']].append(v)
 assert set(d)=={'region','sketch'} and all(len(v)==2 for v in d.values())
 results[arm]=d
fields=('candidateHash','planHash','targets','encodes','changes')
print("method\ttargets\tencodes\tchanges\tfield\tbaseMedian\tnativeMedian\tbaseRankShare\tnativeRankShare")
for method,b in results['base'].items():
 n=results['native'][method]
 assert len({tuple(v[f] for f in fields) for v in b+n})==1,(method,b,n)
 for k in ('cpuNS','wallNS','rankNS'):
  print(method,*[b[0][f] for f in fields[2:]],k,median(int(x[k]) for x in b),median(int(x[k]) for x in n),*(round(median(int(x['rankNS'])/max(1,int(x['cpuNS'])) for x in l),5) for l in (b,n)),sep='\t')
