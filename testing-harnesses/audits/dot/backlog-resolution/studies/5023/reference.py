"""Exact logical range-partition placement model over actual metadata chronology."""
import bisect,collections,gzip,hashlib,json,statistics,sys
events=[json.loads(l) for l in gzip.open(sys.argv[1],'rt')];assert len(events)==21559
def encode(e):return json.dumps(e,sort_keys=True,separators=(',',':')).encode()
def key(e):return f"{e['project']}/{e['t']:020d}/{e['id']}"
chron=sorted(events,key=lambda x:(x['t'],x['id']));allrows={key(e):encode(e) for e in chron};assert len(allrows)==len(events)
def weight(k,v):return len(k.encode())+len(v)
def digest(rows):
 h=hashlib.sha256(b'ZeroS3 range partition reference v1\0')
 for k,v in sorted(rows.items()):h.update(k.encode()+b'\0'+hashlib.sha256(v).digest())
 return h.hexdigest()
def fences(rows,n):
 a=sorted(rows);total=sum(weight(k,rows[k]) for k in a);target=total/n;out=[];seen=0
 for i,k in enumerate(a):
  if len(out)<n-1 and seen>=(len(out)+1)*target and i>0:out.append(k)
  seen+=weight(k,rows[k])
 return out
def ranges_of(rows,fs):
 g=[[] for _ in range(len(fs)+1)]
 for k in sorted(rows):g[bisect.bisect_right(fs,k)].append(k)
 return g
def loads(rows,gs):return [sum(weight(k,rows[k]) for k in g) for g in gs]
def assign(ws,n):
 node=[0]*n;out=[0]*len(ws)
 for i in sorted(range(len(ws)),key=lambda i:(-ws[i],i)):
  j=min(range(n),key=lambda k:(node[k],k));out[i]=j;node[j]+=ws[i]
 return out
def nodebytes(ws,a,n):
 out=[0]*n
 for j,x in zip(a,ws):out[j]+=x
 return out
def rebalance(ws,a,n,target):
 a=a.copy();moves=0
 for _ in range(len(a)):
  ls=nodebytes(ws,a,n);old=max(ls);bad=max(range(n),key=lambda j:(ls[j],-j));best=None
  if old<=target:break
  for i,v in enumerate(ws):
   if a[i]!=bad or v==0:continue
   for dest in range(n):
    if dest==bad:continue
    q=ls.copy();q[bad]-=v;q[dest]+=v
    if max(q)>=old:continue
    score=(max(q),v,dest,i)
    if best is None or score<best:best=score
  if best is None:break
  _,v,dest,i=best;a[i]=dest;moves+=1
 return a,moves

def budget_balance(rows,gs,ws,a,n,last,budget,total):
 a=a.copy();spent=0;count=0;used=set();target=total/n
 # Existing-byte budget only; one move per range during one planned cut.
 # New rows can be initially placed at the selected member.
 for _ in range(len(a)):
  ls=nodebytes(ws,a,n);oldscore=sum((x-target)**2 for x in ls)
  if max(ls)<=1.2*target and min(ls)>=.8*target:break
  best=None
  for i,w in enumerate(ws):
   if i in used or w==0:continue
   src=a[i]
   for dest in range(n):
    if dest==src:continue
    cost=sum(weight(k,rows[k]) for k in gs[i] if k in last and last[k]!=dest)
    if spent+cost>budget:continue
    trial=ls.copy();trial[src]-=w;trial[dest]+=w
    if max(trial)>max(ls):continue
    gain=oldscore-sum((x-target)**2 for x in trial)
    if gain<=0:continue
    # Relative load deviation is primary; charge and deterministic tie-breaks.
    score=(-gain/max(cost,1),max(trial),cost,i,dest)
    if best is None or score<best:best=score
  if best is None:break
  _,_,cost,i,dest=best;a[i]=dest;used.add(i);spent+=cost;count+=1
 return a,count,spent
for n in (4,8):
 for frac in (.005,.02,.05):
  rows={};f=None;a=None;last={};cumulative=0;total_merges=0;total_splits=0
  for ep in range(1,13):
   for e in chron[(ep-1)*len(chron)//12:ep*len(chron)//12]:rows[key(e)]=allrows[key(e)]
   if ep>=7:
    for k in sorted(rows)[ep*11:ep*11+24]:rows.pop(k)
   total=sum(weight(k,v) for k,v in rows.items());target=total/(n*4)
   if f is None:f=fences(rows,n*4);gs=ranges_of(rows,f);ws=loads(rows,gs);a=assign(ws,n)
   else:gs=ranges_of(rows,f);ws=loads(rows,gs)
   # Merge same-owner neighbors strictly below the lower threshold; no movement.
   merged=0;i=0
   while i<len(ws)-1:
    if a[i]==a[i+1] and ws[i]+ws[i+1] < target*.8:
     f.pop(i);a.pop(i+1);ws[i]+=ws.pop(i+1);gs[i]+=gs.pop(i+1);merged+=1
    else:i+=1
   split=0
   while True:
    i=max(range(len(ws)),key=lambda i:ws[i])
    if ws[i]<=target*1.65 or len(gs[i])<2:break
    g=gs[i];half=ws[i]/2;seen=0;at=1
    for j,k in enumerate(g[:-1]):
     seen+=weight(k,rows[k])
     if seen>=half:at=j+1;break
    f.insert(i,g[at]);a.insert(i,a[i]);split+=1;gs=ranges_of(rows,f);ws=loads(rows,gs)
   total_merges+=merged;total_splits+=split
   budget=int(total*frac);a,moves,spent=budget_balance(rows,gs,ws,a,n,last,budget,total)
   assignment={k:a[i] for i,g in enumerate(gs) for k in g};assert set(assignment)==set(rows)
   moved=sum(weight(k,rows[k]) for k in rows if k in last and last[k]!=assignment[k]);assert moved==spent and moved<=budget
   cumulative+=moved;last=assignment
   per=[{} for _ in range(n)]
   for k,j in assignment.items():per[j][k]=rows[k]
   restored={k:v for shard in per for k,v in shard.items()};assert restored==rows
   lb=[sum(weight(k,v) for k,v in sh.items()) for sh in per];ks=sorted(rows);queries=[]
   for project in sorted({e['project'] for e in events}):queries.append((project+'/',project+'0'))
   for j in range(32):
    pos=(j*7919)%len(ks);queries.append((ks[pos],ks[min(pos+32,len(ks)-1)]+'\uffff'))
   fan=[]
   for lo,hi in queries:
    want={k:rows[k] for k in ks[bisect.bisect_left(ks,lo):bisect.bisect_left(ks,hi)]}
    loidx=bisect.bisect_right(f,lo);hiidx=bisect.bisect_left(f,hi);route=set(a[loidx:hiidx+1])
    got={k:v for j in route for k,v in per[j].items() if lo<=k<hi};assert got==want
    fan.append(len(route))
   print(json.dumps(dict(nodes=n,epoch=ep,budget_fraction=frac,budget_bytes=budget,moved_bytes=moved,cumulative_moved=cumulative,max_load=max(lb)/(total/n),min_load=min(lb)/(total/n),mean_deviation=sum(abs(x-total/n) for x in lb)/total,queries=len(queries),fanout_avg=sum(fan)/len(fan),ranges=len(a),splits=split,merges=merged,total_splits=total_splits,total_merges=total_merges,moves=moves,logicalSHA=digest(rows),exact=True),sort_keys=True),flush=True)
