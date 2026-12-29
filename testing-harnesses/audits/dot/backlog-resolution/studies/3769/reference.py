"""Observed physical payload sets, task-boundary cache accounting, not an execution trace."""
import json,random,collections,sys,hashlib
paths=json.load(open(sys.argv[1]));trace=json.load(open(sys.argv[2]))
files={x['Path']:x for x in paths['Files']};inventory={x['SHA']:x['Stored'] for x in paths['Chunks']}
assert len(files)==1050 and all(n>0 for n in inventory.values())
# Inline bytes are charged separately as path-associated virtual working set.
# This does not charge all metadata/framing/directory records.
for x in files.values():
 if x['Inline']:
  k='inline:'+x['SHA'];inventory.setdefault(k,x['Inline']);assert inventory[k]==x['Inline']
sets={}
for t in trace['tasks']:
 needed=set()
 for p in t['paths']:
  a=files[p['path']];assert a['SHA']==p['sha'] and a['Logical']==p['size']
  if a['Chunks'] is None:assert a['Logical']==a['Inline']+a['Holes']
  needed.update(a['Chunks'] or [])
  if a['Inline']:needed.add('inline:'+a['SHA'])
 assert needed<=inventory.keys();sets[t['task']]=needed
train=list(sets)[:12];held=list(sets)[12:];assert len(held)==6
total=sum(inventory.values())
def size(a):return sum(inventory[k]for k in a)
def fit(candidates,budget,score):
 out=set();used=0
 for k in sorted(candidates,key=lambda k:(score(k),k)):
  n=inventory[k]
  if used+n<=budget:out.add(k);used+=n
 return out
def run(mode,order,budget):
 freq=collections.Counter(k for t in train for k in sets[t])
 # Preposition from actual completed training tasks, not heldout.
 static=fit(freq,budget,lambda k:(-freq[k]/inventory[k],-freq[k],inventory[k]))
 cache=set();last={};count=collections.Counter();priming=0
 # Every policy may learn from training (actual preceding demand). Prime
 # dynamic policies using those tasks; cost charged separately and exact.
 def select(c,t,i,sequence):
  for k in sets[t]:last[k]=i;count[k]+=1
  offered=c|sets[t]
  if mode=='recency':key=lambda k:(-last[k],-count[k],inventory[k])
  elif mode=='frequency':key=lambda k:(-count[k],-last[k],inventory[k])
  elif mode=='hybrid':key=lambda k:(-(count[k]/(1+i-last[k])),inventory[k],-last[k])
  elif mode=='clairvoyant':
   next_use={k:next((j for j in range(i+1,len(sequence))if k in sets[sequence[j]]),len(sequence)+1)for k in offered}
   key=lambda k:(next_use[k],inventory[k],-count[k])
  else:raise AssertionError(mode)
  return fit(offered,budget,key)
 if mode=='static':cache=static;priming=size(cache)
 else:
  # No clairvoyant use of heldout during training: use same recency warmup.
  for i,t in enumerate(train):
   priming+=size(sets[t]-cache)
   old=mode
   if old=='clairvoyant':mode='recency'
   cache=select(cache,t,i,train)
   mode=old
 warm=size(cache);miss=0;hit_tasks=0;misses=[]
 # index continues monotonically for online recency and freq.
 seq=train+order
 for i,t in enumerate(order,start=len(train)):
  need=sets[t];missing=size(need-cache);miss+=missing;hit_tasks+=missing==0
  misses.append(dict(task=t,need=size(need),miss=missing))
  if mode!='static':cache=select(cache,t,i,seq)
  assert size(cache)<=budget
 return dict(mode=mode,priming=priming,warm_payload=warm,heldout_miss=miss,heldout_full_tasks=hit_tasks,requests=misses)
results=[]
orders=[held,held[::-1]]
for seed in [13769,23769,33769,43769,53769,63769]:
 q=held.copy();random.Random(seed).shuffle(q);orders.append(q)
for fraction in [.005,.01,.02,.05,.10,.20,.40]:
 budget=int(total*fraction)
 for j,order in enumerate(orders):
  rows=[run(m,order,budget) for m in ('static','recency','frequency','hybrid','clairvoyant')]
  for r in rows:
   assert sum(x['miss']for x in r['requests'])==r['heldout_miss']
  results.append(dict(fraction=fraction,budget=budget,order=j,rows=rows))
print(json.dumps(dict(total_payload_model=total,unique_records=len(inventory),training=train,heldout=held,records=results),sort_keys=True,separators=(',',':')))
