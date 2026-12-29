"""Exact physical page-span accounting on independently parsed Arrow row-group corpus.
No actual I/O scheduling, cache, or latency claims. Every query is deterministic.
"""
import json,random,statistics,pathlib
base=pathlib.Path(__file__).resolve().parents[1]
fixed=json.loads((base/'3912/out/result.json').read_text())
var=json.loads((base/'3929/out/result.json').read_text())
files=fixed['files']+[dict(group='variable',**f) for f in var['files']]
rows=[]
for f in files:
 groups={}
 for p in f['pages']:
  if p['kind']=='data':
   groups[p['group']]=max(groups.get(p['group'],0),p['hi'])
 assert list(sorted(groups))==list(range(len(groups)))
 starts={};n=0
 for g,k in sorted(groups.items()):
  starts[g]=n;n+=k
 rng=random.Random(59377)
 for width in (1,32,512,4096,n):
  samples=[(0,n)] if width==n else [(rng.randrange(n-width+1),width)for _ in range(64)]
  for cols in ((0,),(1,),(0,1,2,3)):
   costs=[]
   for lo,w in samples:
    hi=lo+w
    gs={g for g,k in groups.items()if starts[g]<hi and lo<starts[g]+k}
    pages=[p for p in f['pages']if p['group']in gs and p['col']in cols]
    group_cost=sum(p['length']for p in pages)
    data=[p for p in pages if p['kind']=='data'and starts[p['group']]+p['lo']<hi and lo<starts[p['group']]+p['hi']]
    sel={(p['group'],p['col'])for p in data}
    dictionary=[p for p in pages if p['kind']=='dictionary'and(p['group'],p['col'])in sel]
    page_cost=sum(p['length']for p in data+dictionary)
    for col in cols:
     cov=sum(max(0,min(hi,starts[p['group']]+p['hi'])-max(lo,starts[p['group']]+p['lo']))for p in data if p['col']==col)
     assert cov==w
    assert page_cost<=group_cost
    costs.append((group_cost,page_cost,len(gs),len(data+dictionary)))
   rows.append(dict(layout=f['group'],mode=f['mode'],dictionary=f['dictionary'],version=f['version'],width=width if width!=n else 'all',columns=list(cols),queries=len(costs),median=[statistics.median(v[i]for v in costs)for i in range(4)],total=[sum(v[i]for v in costs)for i in range(4)]))
# Compute paired variable/fixed exact logical byte ratios for each workload family across versions.
ratios=[]
for v in rows:
 if v['layout']!='variable':continue
 for f in rows:
  if f['layout'] not in (8192,32768):continue
  if all(v[k]==f[k]for k in ('mode','dictionary','version','width','columns')):
   ratios.append(dict(layout=f['layout'],mode=v['mode'],dictionary=v['dictionary'],version=v['version'],width=v['width'],columns=v['columns'],group_ratio=v['total'][0]/f['total'][0],page_ratio=v['total'][1]/f['total'][1]))
print(json.dumps(dict(rows=rows,comparisons=ratios),sort_keys=True,separators=(',',':')))
