"""Multiple held-out task splits over actual 3716 observed image paths."""
import collections,hashlib,json,random,statistics,sys
r=json.load(open(sys.argv[1]));deps={};sizes={}
for t in r['tasks']:
 deps[t['task']]={x['sha']for x in t['paths']}
 for x in t['paths']:
  h,n=x['sha'],x['size'];assert h not in sizes or sizes[h]==n;sizes[h]=n
names=list(deps);total=r['image_unique_bytes']
def cost(keys):return sum(sizes[k]for k in keys)
def complete(keys,tasks):return sum(deps[t]<=keys for t in tasks)
def policy(train,budget,mode,portion=.5):
 freq=collections.Counter(k for t in train for k in deps[t])
 order=sorted(freq,key=lambda h:(-freq[h]/max(1,sizes[h]),h))
 selected=set();spent=0
 def fill(limit):
  nonlocal spent
  for k in order:
   if k not in selected and spent+sizes[k]<=limit:selected.add(k);spent+=sizes[k]
 def close():
  nonlocal selected,spent
  while True:
   before=complete(selected,train);opts=[]
   for task in train:
    add=deps[task]-selected;n=cost(add)
    if add and spent+n<=budget:
     gain=complete(selected|add,train)-before
     opts.append((gain/max(1,n),gain,-n,task,add))
   if not opts:return
   add=max(opts,key=lambda x:x[:4])[-1];selected|=add;spent+=cost(add)
 if mode=='frequency':fill(budget)
 elif mode=='closure':close()
 elif mode=='closure-fill':close();fill(budget)
 else:fill(int(budget*portion));close();fill(budget)
 assert cost(selected)==spent<=budget
 return selected
splits=[(names[:12],names[12:])];rng=random.Random(3717)
for i in range(23):
 q=names[:];rng.shuffle(q);splits.append((sorted(q[:12]),sorted(q[12:])))
rows=[]
for i,(train,test) in enumerate(splits):
 for frac in (.02,.05,.1,.2):
  budget=int(total*frac)
  for mode,p in [('frequency',0),('closure',0),('closure-fill',0),('hybrid-25',.25),('hybrid-50',.5),('hybrid-75',.75)]:
   selected=policy(train,budget,mode,p)
   absent=sum(cost(deps[t]-selected)for t in test)
   denom=sum(cost(deps[t])for t in test)
   rows.append(dict(split=i,train=train,holdout=test,fraction=frac,mode=mode,selected_bytes=cost(selected),train_complete=complete(selected,train),holdout_complete=complete(selected,test),holdout_missing_fraction=absent/denom))
summary=[]
for frac in (.02,.05,.1,.2):
 for mode in ('frequency','closure','closure-fill','hybrid-25','hybrid-50','hybrid-75'):
  q=[x for x in rows if x['fraction']==frac and x['mode']==mode]
  summary.append(dict(fraction=frac,mode=mode,train_mean=statistics.mean(x['train_complete']for x in q),holdout_mean=statistics.mean(x['holdout_complete']for x in q),holdout_missing_mean=statistics.mean(x['holdout_missing_fraction']for x in q),holdout_min=min(x['holdout_complete']for x in q),holdout_max=max(x['holdout_complete']for x in q)))
print(json.dumps(dict(source_sha=hashlib.sha256(open(sys.argv[1],'rb').read()).hexdigest(),rows=rows,summary=summary),indent=2))
