"""DF225 session-window generation model: exact replacement rows and tombstones.
Actual PEP700 source, controlled delayed/duplicate delivery, real zlib encoding
of independent model rows. No ZeroS3 wire or native disk claim.
"""
import sys,pathlib,gzip,json,collections,bisect,hashlib,zlib
DAY=86400*1000000
rows=list(map(json.loads,gzip.decompress(pathlib.Path(sys.argv[1]).read_bytes()).splitlines()))
def val(x):return(1,x,x,x)
def merge_agg(a,b):return(a[0]+b[0],a[1]+b[1],min(a[2],b[2]),max(a[3],b[3]))
def delivered():
 a=[]
 for r in rows:
  x=int(r['id'][:4],16);delay=(35 if x<4096 else 7 if x<12288 else 0)*DAY
  a.append((r['t']+delay,r['id'],r))
  if x%19==0:a.append((r['t']+delay+3*DAY,r['id']+'dup',r))
 return [r for _,_,r in sorted(a)]
def oracle(events,gap):
 by=collections.defaultdict(list)
 for r in events:by[r['key']].append((r['t'],r['v']))
 out={}
 for k,rs in by.items():
  rs.sort();a=z=None;agg=None
  for t,v in rs:
   if z is None or t-z>gap:
    if agg is not None:out[k,a]=(z,agg)
    a=z=t;agg=val(v)
   else:z=t;agg=merge_agg(agg,val(v))
  if agg is not None:out[k,a]=(z,agg)
 return out
def encode(data):
 wire=json.dumps([[k,t,v] for (k,t),v in sorted(data.items())],separators=(',',':')).encode()
 compressed=zlib.compress(wire,6)
 return hashlib.sha256(wire).hexdigest(),len(compressed),len(wire)
def materialize(runs):
 d={}
 for m in runs:d.update(m)
 return {k:v for k,v in d.items() if v is not None}
for gap in (3600*1000000,DAY,7*DAY):
 stream=delivered();seen=set();unique=[];state=collections.defaultdict(list);prior={};versions=[]
 for i,r in enumerate(stream):
  if r['id'] not in seen:
   seen.add(r['id']);unique.append(r);k=r['key'];t=r['t'];v=val(r['v'])
   ss=state[k];j=bisect.bisect_right(ss,t,key=lambda x:x[0]);a=z=t;lo=hi=j
   if j and ss[j-1][1]+gap>=t:
    lo=j-1;x,y,w=ss[lo];a=min(a,x);z=max(z,y);v=merge_agg(v,w)
   if j<len(ss) and ss[j][0]-gap<=z:
    hi=j+1;x,y,w=ss[j];a=min(a,x);z=max(z,y);v=merge_agg(v,w)
   ss[lo:hi]=[(a,z,v)]
  if (i+1)%512==0 or i==len(stream)-1:
   current={(k,a):(z,v) for k,ss in state.items() for a,z,v in ss}
   assert current==oracle(unique,gap)
   versions.append(current)
 # All retained generation states are already independently rebuilt.
 for policy in ('snapshot','runs-keep-tomb','runs-full-drop'):
  runs=[];history=[];blobs={};written=0;logical=0;prev={};merges=0;tombs=0;drops=0;heads=[]
  def add(data):
   nonlocal_dummy=0
   d,n,raw=encode(data);blobs[d]=n
   return d,n,raw
  for current in versions:
   if policy=='snapshot':new=current
   else:
    new={k:None for k in prev.keys()-current.keys()}
    new.update({k:v for k,v in current.items() if prev.get(k)!=v})
    tombs+=sum(v is None for v in new.values())
   d,n,raw=add(new);written+=n;logical+=raw
   runs=[(new,d)] if policy=='snapshot' else runs+[(new,d)]
   if policy!='snapshot':
    # Size-ratio merging on serialized row counts, newest replacement wins.
    while len(runs)>=2 and len(runs[-2][0])<=2*max(1,len(runs[-1][0])):
     older,_=runs[-2];newer,_=runs[-1];m=older.copy();m.update(newer)
     runs=runs[:-2]
     if policy=='runs-full-drop' and not runs:
      drops+=sum(v is None for v in m.values());m={k:v for k,v in m.items() if v is not None}
     dd,nn,rr=add(m);written+=nn;logical+=rr;merges+=1;runs.append((m,dd))
   assert materialize([m for m,d in runs])==current
   # Keep immutable references to exact generation's runs.
   history.append(tuple(runs))
   head=json.dumps([d for _,d in runs],separators=(',',':')).encode();heads.append(len(zlib.compress(head,6)))
   prev=current
  for i,rr in enumerate(history):assert materialize([m for m,d in rr])==versions[i]
  retention={}
  for keep in (1,3,10,len(history)):
   selected=history[-keep:];ids={d for rr in selected for _,d in rr}
   retention[str(keep)]=sum(blobs[d] for d in ids)+sum(heads[-keep:])
  print(json.dumps(dict(gap_hours=gap//(3600*1000000),policy=policy,generations=len(versions),events=len(unique),final_sessions=len(versions[-1]),run_merges=merges,added_tombstones=tombs,safe_full_drops=drops,written_model_bytes=written+sum(heads),serialized_uncompressed_row_bytes=logical,retained_model_bytes=retention,final_runs=len(runs),exact=True),sort_keys=True),flush=True)
