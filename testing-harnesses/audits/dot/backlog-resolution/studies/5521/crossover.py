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
def indexed(seg,a,b):
 if a==b:return 0,0,0
 j=bisect.bisect_right(seg,(a,1<<64))-1;assert j>=0
 x=y=steps=0
 for i in range(j,len(seg)-1):
  l,n=seg[i];h,_=seg[i+1]
  if l>=b:break
  w=max(0,min(b,h)-max(a,l));x+=n*w;y+=w if n else 0;steps+=1
 return x,y,steps
def sweepMin(seg,qs):
 asks=sorted((v,i,k)for i,(a,b)in enumerate(qs)for k,v in enumerate((a,b)));r=[[None,None]for _ in qs]
 start=asks[0][0];j=bisect.bisect_right(seg,(start,1<<64))-1;assert j>=0;last=start;n=seg[j][1];a=p=steps=0
 for t,i,k in asks:
  while j+1<len(seg)and seg[j+1][0]<=t:
   j+=1;h,new=seg[j];a+=n*(h-last);p+=h-last if n else 0;last=h;n=new;steps+=1
  r[i][k]=(a+n*(t-last),p+(t-last if n else 0))
 return [(v[1][0]-v[0][0],v[1][1]-v[0][1])for v in r],steps
def test(name,d,rows,coords,mode):
 rng=random.Random(5521+d);nodes=sorted(rows);hubs=sorted(nodes,key=lambda u:(-sum(max((n for _,n in v),default=0)for v in rows[u].values()),u))[:6]
 chosen=sorted(set(hubs+nodes[17::max(1,len(nodes)//24)]));assert len(chosen)>=20
 curves=[]
 for v in chosen:
  for labels in (None,(-1,),(0,1),(2,)):
   ds=rows[v];curve=merge(list(ds.values())if labels is None else [ds[k]for k in labels if k in ds]);seg=segments(curve,coords)
   plans={}
   for shape in ('short','long'):
    q=[]
    for i in range(64):
     if shape=='short':
      j=rng.randrange(0,N-1);a=coords[j];b=coords[min(N,j+1+rng.randrange(2))]
     else:
      j=rng.randrange(0,N//3);k=rng.randrange(2*N//3,N+1);a=coords[j];b=coords[k]
     q.append((a,b))
    plans[shape]=q
   curves.append((curve,seg,plans))
 records=[]
 for shape in ('short','long'):
  for count in (1,4,16,64):
   loads=[(curve,seg,plans[shape][:count])for curve,seg,plans in curves]
   steps=0;swsteps=0;entries=0;check=[0,0]
   for curve,seg,qs in loads:
    pr=prefix(seg);entries+=len(seg);sw,n=sweepMin(seg,qs);swsteps+=n
    for (a,b),y in zip(qs,sw):
     x,p,k=indexed(seg,a,b);steps+=k;assert (x,p)==prefquery(pr,a,b)==dense(curve,coords,a,b)==y;check[0]+=x;check[1]+=p
   # Separate repeated-query prep once from baseline's query binary search. All
   # timing includes requested preparation, not an already-warm prefix.
   times={k:[]for k in ('indexed','prefix','sweep')}
   for rep in range(3):
    for k in list(times)[rep:]+list(times)[:rep]:
     x=y=0;st=time.perf_counter_ns()
     for curve,seg,qs in loads:
      if k=='indexed':
       for a,b in qs:u,v,_=indexed(seg,a,b);x+=u;y+=v
      elif k=='prefix':
       pr=prefix(seg)
       for a,b in qs:u,v=prefquery(pr,a,b);x+=u;y+=v
      else:
       vals,_=sweepMin(seg,qs)
       for u,v in vals:x+=u;y+=v
     times[k].append(time.perf_counter_ns()-st);assert [x,y]==check
   rr={'dataset':name,'direction':d,'mode':mode,'shape':shape,'per_curve':count,'curves':len(curves),'queries':len(curves)*count,'indexed_steps':steps,'prepared_entries':entries,'sweep_steps':swsteps,'median_ns':{k:int(statistics.median(v))for k,v in times.items()}}
   records.append(rr);print(rr,flush=True)
 return records

results=[]
dates=[int(datetime.datetime.strptime(x['name'].removeprefix('as-caida').removesuffix('.txt'),'%Y%m%d').replace(tzinfo=datetime.timezone.utc).timestamp())for x in ns['source']['revision_manifest']];assert len(dates)==N and dates==sorted(dates)
for d in range(2):
 b=(P/f'5506/out/degree{d}.carrier').read_bytes();rows,_=ns['table'](b,b'ZGD1',d,60);allrows={}
 for r in rows:allrows.update(ns['decode'](ns['payload'](b,r),r))
 results.extend(test('CAIDA',d,allrows,list(range(N+1)),'ordinal'))
 results.extend(test('CAIDA',d,allrows,dates+[dates[-1]],'elapsed-step-hold'))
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
  results.extend(test(file,d,rows,list(range(N+1)),'ordinal'))
  results.extend(test(file,d,rows,cuts+[cuts[-1]],'elapsed-step-hold'))
(out/'break-even.json').write_text(json.dumps(results,indent=2)+'\n')
