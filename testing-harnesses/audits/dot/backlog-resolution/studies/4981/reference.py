"""DF225 sliding pane follow-up: exact multi-resolution materialization.
Reproduce direct results from actual verified PyPI project artifact metadata.
"""
import pathlib,sys,gzip,json,math,collections
rows=list(map(json.loads,gzip.decompress(pathlib.Path(sys.argv[1]).read_bytes()).splitlines()))
DAY=86400*1000000
def val(x):return(1,x,x,x)
def merge(a,b):
 if a is None:return b
 if b is None:return a
 return (a[0]+b[0],a[1]+b[1],min(a[2],b[2]),max(a[3],b[3]))
def delivery():
 a=[]
 for r in rows:
  i=int(r['id'][:4],16);dt=(35 if i<4096 else 7 if i<12288 else 0)*DAY
  a.append((r['t']+dt,r['id'],r))
  if i%19==0:a.append((r['t']+dt+3*DAY,r['id']+'dup',r))
 return [r for _,_,r in sorted(a)]
stream=delivery()
for width,step in ((28,1),(28,7),(30,7),(90,1)):
 direct={};seen=set();base=math.gcd(width,step)
 for r in stream:
  if r['id'] in seen:continue
  seen.add(r['id']);t=r['t']//DAY;k=r['key'];v=val(r['v']);s=t//step*step
  while s+width>t:key=(k,s);direct[key]=merge(direct.get(key),v);s-=step
 schedules=[('single',[base]),('dyadic',[base*i for i in (1,2,4,8,16,32,64) if base*i<=width]),('sparse-dyadic',[base*i for i in (1,4,16,64) if base*i<=width]),('aligned-calendar',[base*i for i in (1,7,28,84) if base*i<=width])]
 for label,levels in schedules:
  seen=set();state={};dirty=set();updates=dirty_rows=0
  for n,r in enumerate(stream):
   if r['id'] not in seen:
    seen.add(r['id']);t=r['t']//DAY;k=r['key'];v=val(r['v'])
    for size in levels:
     key=(k,size,t//size*size);state[key]=merge(state.get(key),v);dirty.add(key);updates+=1
   if (n+1)%512==0 or n==len(stream)-1:dirty_rows+=len(dirty);dirty.clear()
  probes=0;max_probes=0;hist=collections.Counter()
  for (k,s),want in direct.items():
   a=s;z=s+width;got=None;np=0
   while a<z:
    n=next(x for x in reversed(levels) if a%x==0 and a+x<=z)
    got=merge(got,state.get((k,n,a)));a+=n;np+=1
   assert got==want,(width,step,label,k,s)
   probes+=np;max_probes=max(max_probes,np);hist[np]+=1
  # Additional level-size byte in row key: count logical data, not wire or disk.
  logical=sum(41+len(k.encode()) for k,n,s in state)
  print(json.dumps(dict(width=width,step=step,label=label,levels=levels,events=len(seen),updates=updates,dirty_512=dirty_rows,rows=len(state),logical_bytes=logical,windows=len(direct),probes=probes,max_probes=max_probes,probe_hist=dict(hist),exact=True),sort_keys=True),flush=True)
