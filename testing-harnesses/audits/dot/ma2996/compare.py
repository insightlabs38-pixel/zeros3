import json,re,statistics,sys
from pathlib import Path
rows={}
metrics=('cpu','wall','alloc')
for line in Path(sys.argv[1] if len(sys.argv)>1 else 'raw/compact.log').read_text().splitlines():
 if 'MA2996 layout=' not in line:continue
 d={k:int(v) for k,v in re.findall(r'(\w+)=(\d+)',line)}
 group=rows.setdefault((d['layout'],d['q']),{})
 k=(d['pair'],d['arm']);assert k not in group
 group[k]=d
assert len(rows)==6 and all(len(x)==18 for x in rows.values())
results=[]
for (lay,q),a in sorted(rows.items()):
 r={'layout':lay,'q':q,'roots':a[0,0]['roots'],'chunks':a[0,0]['qchunks']}
 for arm,tag in [(1,'candidate'),(2,'placebo')]:
  r[tag]={}
  for m in metrics:
   x=[a[i,0][m] for i in range(6)];y=[a[i,arm][m] for i in range(6)]
   r[tag][m]={'stock':statistics.median(x),'arm':statistics.median(y),'paired':statistics.median([b/a for a,b in zip(x,y)]),'lower':sum(a>b for a,b in zip(x,y))}
 results.append(r)
print(json.dumps(results,indent=2))
