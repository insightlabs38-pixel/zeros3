"""Fixed-budget whole-observed-task placement; exact training coverage primary."""
import json,collections,sys,random
from pathlib import Path
a=json.load(open(sys.argv[1]));b=json.load(open(sys.argv[2]))
files={x['Path']:x for x in a['Files']};sizes={x['SHA']:x['Stored'] for x in a['Chunks']}
for x in files.values():
 if x['Inline']: sizes.setdefault('inline:'+x['SHA'],x['Inline'])
keys=sorted(sizes);idx={k:i for i,k in enumerate(keys)};weights=[sizes[k]for k in keys];total=sum(weights)
def ids(mask):
 while mask:
  bit=mask&-mask;yield bit.bit_length()-1;mask^=bit
def amount(mask):return sum(weights[k]for k in ids(mask))
sets={}
for t in b['tasks']:
 need=set()
 for p in t['paths']:
  x=files[p['path']];assert x['SHA']==p['sha'] and x['Logical']==p['size']
  if x['Chunks'] is None:assert x['Logical']==x['Inline']+x['Holes']
  need.update(x['Chunks'] or [])
  if x['Inline']:need.add('inline:'+x['SHA'])
 sets[t['task']]=sum(1<<idx[k]for k in need)
names=list(sets);splits=[names]
for seed in (13772,23772,33772,43772,53772):
 r=names.copy();random.Random(seed).shuffle(r);splits.append(r)
def measures(cache,tasks):
 return dict(complete=sum(sets[t]&~cache==0 for t in tasks),bytes_missed=sum(amount(sets[t]&~cache)for t in tasks))
def fill(cache,budget,rank):
 left=budget-amount(cache)
 for i in rank:
  if not (cache>>i)&1 and weights[i]<=left:
   cache|=1<<i;left-=weights[i]
 return cache
rows=[]
for split,n in enumerate(splits):
 train=n[:12];held=n[12:];freq=collections.Counter(i for t in train for i in ids(sets[t]))
 rank=sorted(freq,key=lambda i:(-freq[i]/weights[i],-freq[i],weights[i],i))
 # Any placement covering a set of tasks contains their union. Enumerating
 # these 4096 unions proves the maximum feasible COMPLETE training task count.
 unions=[0]
 for t in train:unions += [u|sets[t]for u in unions]
 cost={u:amount(u)for u in set(unions)}
 coverage={u:sum(sets[t]&~u==0 for t in train)for u in cost}
 for f in [.005,.01,.02,.05,.10,.20,.40]:
  budget=int(total*f);feasible=[u for u,c in cost.items()if c<=budget];best=max(coverage[u]for u in feasible)
  # Among equal primary coverage, deterministic minimum-union size then
  # remaining budget filled by training frequency. Do not claim secondary optimum.
  anchor=min((u for u in feasible if coverage[u]==best),key=lambda u:(cost[u],u))
  task=fill(anchor,budget,rank);frequency=fill(0,budget,rank)
  assert amount(task)<=budget and amount(frequency)<=budget
  assert measures(task,train)['complete']==best
  rows.append(dict(split=split,fraction=f,budget=budget,distinct_unions=len(cost),optimal_training_complete=best,
      anchor_bytes=cost[anchor],train=train,held=held,
      task=dict(cache_bytes=amount(task),train=measures(task,train),held=measures(task,held)),
      frequency=dict(cache_bytes=amount(frequency),train=measures(frequency,train),held=measures(frequency,held))))
print(json.dumps(dict(total=total,rows=rows),sort_keys=True,separators=(',',':')))
