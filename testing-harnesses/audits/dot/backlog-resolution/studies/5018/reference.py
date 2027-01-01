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
for n in (4,8):
 rows={};states={m:None for m in ('hash','static','requantile','adaptive')};last={m:{} for m in states};cum=collections.Counter()
 for ep in range(1,13):
  for e in chron[(ep-1)*len(chron)//12:ep*len(chron)//12]:rows[key(e)]=allrows[key(e)]
  # Controlled old-artifact retirement in later cuts; real metadata values retained.
  if ep>=7:
   for k in sorted(rows)[ep*11:ep*11+24]:rows.pop(k)
  for mode in states:
   total=sum(weight(k,v) for k,v in rows.items());splits=moves=0
   if mode=='hash':
    assignment={k:int.from_bytes(hashlib.sha256(k.encode()).digest()[:8],'big')%n for k in rows};f=[];gs=[];a=[];ws=[]
   else:
    old=states[mode]
    if old is None or mode=='requantile':
     f=fences(rows,n*4);gs=ranges_of(rows,f);ws=loads(rows,gs);a=assign(ws,n)
    else:
     f,a=old;f=f.copy();a=a.copy();gs=ranges_of(rows,f);ws=loads(rows,gs)
     if mode=='adaptive':
      # Share metadata-only split initially on current owner. Move only if placement improves max load.
      while True:
       limit=total/(n*4)*1.65;idx=max(range(len(ws)),key=lambda i:ws[i])
       if ws[idx]<=limit or len(gs[idx])<2:break
       g=gs[idx];half=ws[idx]/2;seen=0;at=1
       for i,k in enumerate(g[:-1]):
        seen+=weight(k,rows[k])
        if seen>=half:at=i+1;break
       f.insert(idx,g[at]);a.insert(idx,a[idx]);splits+=1;gs=ranges_of(rows,f);ws=loads(rows,gs)
      a,moves=rebalance(ws,a,n,total/n*1.24)
    states[mode]=(f,a)
    assignment={k:a[i] for i,g in enumerate(gs) for k in g}
   assert set(assignment)==set(rows)
   per=[{} for _ in range(n)]
   for k,j in assignment.items():per[j][k]=rows[k]
   restored={k:v for shard in per for k,v in shard.items()};assert restored==rows
   lb=[sum(weight(k,v) for k,v in sh.items()) for sh in per]
   moved=sum(weight(k,rows[k]) for k in rows if k in last[mode] and last[mode][k]!=assignment[k]);cum[mode]+=moved;last[mode]=assignment
   # Actual package/time prefix queries and small positional windows; exact direct oracle.
   ks=sorted(rows);queries=[]
   for project in sorted({e['project'] for e in events}):
    lo=project+'/';hi=project+'0';queries.append((lo,hi))
   for i in range(32):
    j=(i*7919)%len(ks);queries.append((ks[j],ks[min(j+32,len(ks)-1)]+'\uffff'))
   fan=[];actual_fan=[]
   for lo,hi in queries:
    want={k:rows[k] for k in ks[bisect.bisect_left(ks,lo):bisect.bisect_left(ks,hi)]}
    if mode=='hash':route=range(n)
    else:
     loidx=bisect.bisect_right(f,lo);hiidx=bisect.bisect_left(f,hi);route=set(a[loidx:hiidx+1])
    got={k:v for j in route for k,v in per[j].items() if lo<=k<hi}
    assert got==want
    fan.append(len(route));actual_fan.append(len({assignment[k] for k in want}))
   print(json.dumps(dict(nodes=n,epoch=ep,mode=mode,rows=len(rows),logicalSHA=digest(rows),ranges=len(a) if mode!='hash' else n,max_load_ratio=round(max(lb)/(total/n),6),min_load_ratio=round(min(lb)/(total/n),6),moved_existing_bytes=moved,cumulative_moved_existing_bytes=cum[mode],metadata_splits=splits,range_relocations=moves,queries=len(queries),route_fanout_avg=sum(fan)/len(fan),route_fanout_max=max(fan),actual_fanout_avg=sum(actual_fan)/len(actual_fan),exact=True),sort_keys=True),flush=True)
