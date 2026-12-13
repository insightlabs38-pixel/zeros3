import collections,json,re,statistics,sys
from pathlib import Path
prefix, log, base, axis = sys.argv[1:]
rows=collections.defaultdict(lambda:collections.defaultdict(dict))
for line in Path(log).read_text().splitlines():
 if prefix+' ' not in line or 'pair=' not in line: continue
 x=dict(re.findall(r'(\w+)=([\w-]+)',line))
 rows[tuple(x[k] for k in axis.split(','))][x['pair']][x['arm']]=x
assert rows
out=[]
for key, pairs in rows.items():
 assert len(pairs)==7
 group=dict(zip(axis.split(','),key))
 group['pairs']=len(pairs); group['alternatives']={}
 for arm in sorted(set(next(iter(pairs.values())))-{base}):
  vals={}
  for metric in ['cpu','wall','alloc','mallocs']:
   bb=[int(p[base][metric]) for p in pairs.values()]
   aa=[int(p[arm][metric]) for p in pairs.values()]
   rr=[a/b for a,b in zip(aa,bb) if b]
   vals[metric]={'ratio':round(statistics.median(rr),5) if rr else None,'wins':sum(a<b for a,b in zip(aa,bb)), 'candidate':statistics.median(aa),'baseline':statistics.median(bb)}
  group['alternatives'][arm]=vals
 out.append(group)
print(json.dumps(out,indent=2))
