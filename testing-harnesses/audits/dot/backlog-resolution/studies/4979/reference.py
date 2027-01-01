"""DF225 original sliding/session window idea; actual PEP700 artifact metadata.
Exact integer byte sums, retained prefix semantics, duplicate by ID, no event drop.
Controlled delivery delays are not claimed to have occurred at PyPI.
"""
import sys,pathlib,gzip,json,hashlib,math,collections,random,bisect,time,statistics
path=pathlib.Path(sys.argv[1]);raw=gzip.decompress(path.read_bytes());rows=list(map(json.loads,raw.splitlines()))
DAY=86400*1000000
def val(x):return (1,x,x,x)
def merge(a,b):
 if a is None:return b
 if b is None:return a
 return (a[0]+b[0],a[1]+b[1],min(a[2],b[2]),max(a[3],b[3]))
def delivery(mode):
 if mode=='chronological':return rows
 a=[]
 for r in rows:
  x=int(r['id'][:4],16)
  delay=(35 if x<4096 else 7 if x<12288 else 0)*DAY
  a.append((r['t']+delay,r['id'],r))
  if x%19==0:a.append((r['t']+delay+3*DAY,r['id']+'dup',r))
 return [r for _,_,r in sorted(a)]
def window(d,mode,width,step):
 pane=math.gcd(width,step);direct={};panes={};seen=set();stats=collections.Counter();dd=set();pd=set()
 for i,r in enumerate(d):
  if r['id'] in seen:stats['duplicates']+=1
  else:
   seen.add(r['id']);t=r['t'];k=r['key'];v=val(r['v']);stats['accepted']+=1
   s=t//step*step
   while s+width>t:
    key=(k,s);direct[key]=merge(direct.get(key),v);dd.add(key);s-=step;stats['fanout_updates']+=1
   p=(k,t//pane*pane);panes[p]=merge(panes.get(p),v);pd.add(p);stats['pane_updates']+=1
  if (i+1)%512==0 or i==len(d)-1:
   stats['direct_dirty_512']+=len(dd);stats['pane_dirty_512']+=len(pd);dd.clear();pd.clear()
 # Reconstruct every non-empty direct window plus deterministic absent controls.
 probes=0
 for (k,s),v in direct.items():
  got=None
  for x in range(s,s+width,pane):got=merge(got,panes.get((k,x)));probes+=1
  assert got==v
 stats.update(direct_rows=len(direct),pane_rows=len(panes),all_query_pane_probes=probes,all_query_direct_probes=len(direct))
 # Logical payload only, independent of storage encoding: four 64-bit fields
 # and 8-byte window/pane start plus UTF-8 key. No dedup IDs charged twice.
 stats['direct_logical_bytes']=sum(40+len(k.encode()) for k,s in direct)
 stats['pane_logical_bytes']=sum(40+len(k.encode()) for k,s in panes)
 return dict(kind='sliding',mode=mode,width_days=width//DAY,step_days=step//DAY,pane_days=pane//DAY,**stats)
def full_session(events,gap):
 by=collections.defaultdict(list)
 for r in events:by[r['key']].append((r['t'],r['v']))
 out={}
 for k,rs in by.items():
  rs.sort();start=last=None;a=None
  for t,v in rs:
   if last is None or t-last>gap:
    if a is not None:out[k,start]=(last,a)
    start=t;last=t;a=val(v)
   else:last=t;a=merge(a,val(v))
  if a is not None:out[k,start]=(last,a)
 return out
def session(d,mode,gap):
 state=collections.defaultdict(list);unique=[];seen=set();stats=collections.Counter();old={};peak=0;last_watermark=None
 def flat():return {(k,a):(z,v) for k,ss in state.items() for a,z,v in ss}
 for i,r in enumerate(d):
  if r['id'] in seen:stats['duplicates']+=1
  else:
   seen.add(r['id']);unique.append(r);t=r['t'];k=r['key'];v=val(r['v']);stats['accepted']+=1
   if last_watermark is not None and t<last_watermark:stats['out_of_order']+=1
   last_watermark=t if last_watermark is None else max(t,last_watermark)
   ss=state[k];j=bisect.bisect_right(ss,t,key=lambda a:a[0]);a=z=t
   lo=j;hi=j;left=right=False
   if j>0 and ss[j-1][1]+gap>=t:
    lo=j-1;x,y,w=ss[lo];a=min(a,x);z=max(z,y);v=merge(v,w);left=True
   if j<len(ss) and ss[j][0]-gap<=z:
    hi=j+1;x,y,w=ss[j];a=min(a,x);z=max(z,y);v=merge(v,w);right=True
   if left and right:stats['bridges']+=1
   removed=ss[lo:hi]
   stats['event_tombstones']+=sum(x!=a for x,y,w in removed)
   stats['event_puts']+=1
   ss[lo:hi]=[(a,z,v)]
   if lo>0:assert ss[lo-1][1]+gap<a
   if lo+1<len(ss):assert z+gap<ss[lo+1][0]
  if (i+1)%512==0 or i==len(d)-1:
   new=flat()
   stats['batch_tombstones']+=len(old.keys()-new.keys())
   stats['batch_puts']+=sum(old.get(k)!=v for k,v in new.items())
   peak=max(peak,len(new));old=new
   if (i+1)%4096==0 or i==len(d)-1:
    assert new==full_session(unique,gap)
    stats['prefix_oracles']+=1
 final=flat();assert final==full_session(unique,gap)
 return dict(kind='session',mode=mode,gap_hours=gap//(3600*1000000),rows=len(final),peak_rows=peak,**stats)
for mode in ('chronological','delayed_duplicate'):
 d=delivery(mode)
 for width,step in ((28*DAY,DAY),(28*DAY,7*DAY),(30*DAY,7*DAY),(90*DAY,DAY)):
  print(json.dumps(window(d,mode,width,step),sort_keys=True),flush=True)
 for gap in (3600*1000000,DAY,7*DAY):
  print(json.dumps(session(d,mode,gap),sort_keys=True),flush=True)
