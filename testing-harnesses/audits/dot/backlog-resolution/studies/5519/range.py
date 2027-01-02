import pathlib,collections,bisect,random,json,time,datetime,hashlib,gzip,statistics,math
P=pathlib.Path(__file__).resolve().parents[1];out=pathlib.Path(__file__).parent/'out'
p=P/'5506/degree.py';ns={'__file__':str(p)};exec(p.read_text().split('\ncarriers=[]')[0],ns)
N=122
def merge(curves):
 q=collections.Counter()
 for ls in curves:
  prev=0
  for at,n in ls:q[at]+=n-prev;prev=n
 r=[];n=0
 for at,d in sorted(q.items()):
  if d:n+=d;assert n>=0;r.append((at,n))
 assert n==0;return r
def segments(curve,coords):
 r=[(coords[t],v)for t,v in curve]
 if not r or r[0][0]>coords[0]:r.insert(0,(coords[0],0))
 if r[-1][0]<coords[-1]:r.append((coords[-1],0))
 # Duplicate final physical time for terminal cut is valid, zero width.
 return r
def scan(seg,a,b):
 x=y=steps=0
 for (l,n),(h,_)in zip(seg,seg[1:]):
  steps+=1
  if l>=b:break
  w=max(0,min(b,h)-max(a,l));x+=n*w;y+=w if n>0 else 0
 return x,y,steps
def prefix(seg):
 starts=[];degrees=[];areas=[];pres=[];last=seg[0][0];old=0;total=live=0
 for t,n in seg:
  w=t-last;assert w>=0;total+=old*w;live+=w if old else 0
  starts.append(t);degrees.append(n);areas.append(total);pres.append(live);last=t;old=n
 return starts,degrees,areas,pres
def prefat(p,t):
 a,d,s,y=p;j=bisect.bisect_right(a,t)-1
 assert j>=0
 return s[j]+d[j]*(t-a[j]),y[j]+(t-a[j]if d[j]else 0)
def prefquery(p,a,b):
 x,y=prefat(p,a);u,v=prefat(p,b);return u-x,v-y
def sweep(seg,qs):
 asks=sorted((v,i,k)for i,(a,b)in enumerate(qs)for k,v in enumerate((a,b)));r=[[None,None]for _ in qs]
 j=0;last,n=seg[0];a=p=0;steps=0
 for t,i,k in asks:
  while j+1<len(seg)and seg[j+1][0]<=t:
   j+=1;h,new=seg[j];a+=n*(h-last);p+=h-last if n else 0;last=h;n=new;steps+=1
  r[i][k]=(a+n*(t-last),p+(t-last if n else 0))
 return [(v[1][0]-v[0][0],v[1][1]-v[0][1])for v in r],steps
def dense(curve,coords,a,b):
 # Independent per-cut occupancy by the original canonical start events.
 x=y=0
 for i in range(len(coords)-1):
  j=bisect.bisect_right(curve,(i,1<<64))-1;n=curve[j][1]if j>=0 else 0
  w=max(0,min(b,coords[i+1])-max(a,coords[i]));x+=w*n;y+=w if n else 0
 return x,y
def test(name,d,rows,coords,mode):
 # Same deterministic query windows across algorithms; all source aggregate
 # degree curves checked previously against raw directed snapshots.
 rng=random.Random(5519+d)
 nodes=sorted(rows);hubs=sorted(nodes,key=lambda u:(-sum(max((n for _,n in v),default=0)for v in rows[u].values()),u))[:12]
 chosen=sorted(set(hubs+nodes[17::max(1,len(nodes)//64)]));assert len(chosen)>=40
 loads=[]
 for v in chosen:
  for labels in (None,(-1,),(0,1),(2,)):
   ds=rows[v]
   curve=merge(list(ds.values())if labels is None else [ds[k]for k in labels if k in ds]);s=segments(curve,coords)
   lo,hi=coords[0],coords[-1];qs=[(lo,hi),(hi,hi),(lo,lo),(lo,min(hi,lo+1)),(max(lo,hi-1),hi)]
   for i in range(59):
    a=rng.randrange(lo,hi+1);b=rng.randrange(a,hi+1);qs.append((a,b))
   loads.append((curve,s,qs))
 steps=0;sweepSteps=0;entryCount=0;queries=0;totalCheck=[0,0]
 for curve,s,qs in loads:
  pref=prefix(s);entryCount+=len(s);sw,n=sweep(s,qs);sweepSteps+=n
  for (a,b),y in zip(qs,sw):
   x,p,k=scan(s,a,b);steps+=k;assert (x,p)==prefquery(pref,a,b)==dense(curve,coords,a,b)==y;queries+=1;totalCheck[0]+=x;totalCheck[1]+=p
 times={k:[]for k in ('scan','prefix','sweep')}
 for rep in range(3):
  for k in list(times)[rep:]+list(times)[:rep]:
   x=y=0;start=time.perf_counter_ns()
   for curve,s,qs in loads:
    if k=='scan':
     for a,b in qs:u,v,_=scan(s,a,b);x+=u;y+=v
    elif k=='prefix':
     pr=prefix(s)
     for a,b in qs:u,v=prefquery(pr,a,b);x+=u;y+=v
    else:
     ret,_=sweep(s,qs)
     for u,v in ret:x+=u;y+=v
   times[k].append(time.perf_counter_ns()-start);assert [x,y]==totalCheck
 res={'dataset':name,'direction':d,'mode':mode,'vertices':len(chosen),'curves':len(loads),'queries':queries,'scan_event_steps':steps,'prepared_event_entries':entryCount,'sweep_event_steps':sweepSteps,'prefix_binary_queries':2*queries,'prefix_retained_scalar_entries':4*entryCount,'exact_aggregate':totalCheck,'median_reference_ns':{k:int(statistics.median(v))for k,v in times.items()}}
 print(res,flush=True);return res
results=[]
dates=[int(datetime.datetime.strptime(x['name'].removeprefix('as-caida').removesuffix('.txt'),'%Y%m%d').replace(tzinfo=datetime.timezone.utc).timestamp())for x in ns['source']['revision_manifest']];assert len(dates)==N and dates==sorted(dates)
for d in range(2):
 b=(P/f'5506/out/degree{d}.carrier').read_bytes();rows,_=ns['table'](b,b'ZGD1',d,60);allrows={}
 for r in rows:allrows.update(ns['decode'](ns['payload'](b,r),r))
 results.append(test('CAIDA',d,allrows,list(range(N+1)),'ordinal'))
 results.append(test('CAIDA',d,allrows,dates+[dates[-1]],'elapsed-step-hold'))
p2=P/'5517/holdout.py';s={'__file__':str(p2)};exec(p2.read_text().split('\nresults=[]')[0],s)
for file,(sha,n,vertices)in s['fixtures'].items():
 data=(s['root']/file).read_bytes();assert s['hu'](data).hex()==sha
 ev=sorted((t,a,b)for a,b,t in (tuple(map(int,l.split()))for l in gzip.decompress(data).splitlines()if l.strip()and not l.startswith(b'#')));assert len(ev)==n
 start=ev[0][0];span=ev[-1][0]-start+1;cuts=[start+(span*(i+1)+N-1)//N for i in range(N)]
 pairs=collections.defaultdict(list)
 for t,a,b in ev:
  lo=bisect.bisect_right(cuts,t);hi=bisect.bisect_right(cuts,t+7*86400)
  if lo>=hi:continue
  ls=pairs[a,b]
  if ls and lo<=ls[-1][1]:ls[-1]=(ls[-1][0],max(hi,ls[-1][1]))
  else:ls.append((lo,hi))
 nodes=sorted({v for u,w in pairs for v in(u,w)});ds=[{v:[]for v in nodes},{v:[]for v in nodes}]
 for (u,w),sp in pairs.items():ds[0][u].append((w,sp));ds[1][w].append((u,sp))
 for d in range(2):
  rows={v:{0:s['degrees'](ls)}for v,ls in ds[d].items()}
  results.append(test(file,d,rows,list(range(N+1)),'ordinal'))
  results.append(test(file,d,rows,cuts+[cuts[-1]],'elapsed-step-hold'))
(out/'range.json').write_text(json.dumps(results,indent=2)+'\n')
