"""Summarize paired comparisons without flattening A/A into treatment."""
import json,re,statistics,sys
from pathlib import Path
tag=sys.argv[1] if len(sys.argv)>1 else 'MA3000'
rows={}
for line in Path('raw/compact.log').read_text().splitlines():
 if tag+' kind=' not in line:continue
 d=dict(re.findall(r'(\w+)=([\w-]+)',line))
 g=rows.setdefault((d['kind'],d['temp']),{})
 k=(int(d['pair']),int(d['arm']));assert k not in g
 g[k]={m:int(d[m])for m in ('cpu','wall','alloc')}
assert len(rows)==(5 if tag=='MA2999' else 3)
out={}
for (k,t),a in sorted(rows.items()):
 assert len(a)==18
 r={}
 for arm,name in [(1,'candidate'),(2,'placebo')]:
  r[name]={}
  for m in ('cpu','wall','alloc'):
   x=[a[j,0][m]for j in range(6)];y=[a[j,arm][m]for j in range(6)]
   r[name][m]={'old':statistics.median(x),'new':statistics.median(y),'paired':statistics.median([b/a for a,b in zip(x,y)]),'lower':sum(a>b for a,b in zip(x,y))}
 out[k+'/'+t]=r
print(json.dumps(out,indent=2))
