import json
from collections import defaultdict
from pathlib import Path

root=Path(__file__).resolve().parent/'raw'
rows=defaultdict(dict); fixtures={}
allarms={(r,a) for r in range(2) for a in range(3)}
for r,a in sorted(allarms):
 for l in (root/f'r{r}-m{a}.log').read_text().splitlines():
  kv=dict(x.split('=',1) for x in l.split() if '=' in x)
  if 'MA3778 fixture' in l: fixtures[r,a]=kv
  if 'MA3778 work' in l:
   key=f'{kv.pop("shape")}/{kv.pop("round")}/{kv.pop("offset")}/{kv.pop("size")}'
   rows[key][r,a]={k:int(v) for k,v in kv.items()}
assert len(rows)==30 and set(fixtures)==allarms
assert all((v['file'],v['sha'],v['bases'])==(fixtures[0,0]['file'],fixtures[0,0]['sha'],fixtures[0,0]['bases']) for v in fixtures.values())
d={}
for k,row in sorted(rows.items()):
 assert set(row)==allarms
 diffs={}
 for metric in row[0,0]:
  stock=sorted({v[metric] for (_,a),v in row.items() if a!=1})
  after=sorted({v[metric] for (_,a),v in row.items() if a==1})
  if stock!=after:diffs[metric]=[stock,after]
 if diffs:d[k]=diffs
print(json.dumps({'fixture':fixtures[0,0],'recipeIDs':[sorted({v['recipe'] for (_,a),v in fixtures.items() if a==k}) for k in (0,1)],'lanes':len(rows),'changedWork':d},sort_keys=True,indent=2))
