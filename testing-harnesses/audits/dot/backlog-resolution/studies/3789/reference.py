"""Actual SQLite checkpoint histories, exact overlay lookup vs direct references."""
import pathlib,sys,json,hashlib,zlib,random,statistics
base=pathlib.Path(sys.argv[1]);pins=json.load(open(sys.argv[2]));sha=lambda b:hashlib.sha256(b).hexdigest();results=[]
for block in (4096,16384,65536,1048576):
 payload={};maps=[];sizes=[]
 for x in pins:
  b=(base/f"cut{x['cut']:02}.sqlite").read_bytes();assert len(b)==x['bytes']and sha(b)==x['sha'];sizes.append(len(b));m={}
  for i in range(0,len(b),block):
   v=b[i:i+block];h=sha(v)
   if h in payload:assert payload[h]==v
   else:payload[h]=v
   m[i//block]=h
  maps.append(m)
 for interval in (1,4,8,17):
  overlays=[];parents=[]
  for i,m in enumerate(maps):
   if i%interval==0:overlays.append(dict(m));parents.append(None)
   else:
    old=maps[i-1];overlays.append({k:m.get(k)for k in m.keys()|old.keys()if m.get(k)!=old.get(k)});parents.append(i-1)
  def resolve(i,k):
   depth=0
   while i is not None:
    depth+=1
    if k in overlays[i]:return overlays[i][k],depth
    i=parents[i]
   return None,depth
  lookup=[];last=[];exact=0
  for i,m in enumerate(maps):
   result=[];depth=[]
   for j in range((sizes[i]+block-1)//block):
    h,d=resolve(i,j);assert h==m[j];depth.append(d);result.append(payload[h])
   assert sha(b''.join(result))==pins[i]['sha']
   anchor_cut=i//interval*interval;standalone=set(m.values());anchor=set(maps[anchor_cut].values())
   packed=lambda hs:sum(len(zlib.compress(payload[h],3))+48 for h in hs)
   lookup.append(dict(cut=i,max=max(depth),probes=sum(depth),mean=statistics.mean(depth),standalone=packed(standalone),relative=packed(standalone-anchor),anchor=anchor_cut))
   rng=random.Random(378900+i);query=[rng.randrange(len(m))for _ in range(128)]
   for j in query:h,d=resolve(i,j);assert h==m[j];exact+=1
   if i==len(maps)-1:last=[resolve(i,j)[1]for j in query]
  # Fixed 48-byte private modeled reference rows (position/hash/flags), not
  # native SPDK/Ceph/ZeroS3 physical layouts.
  rows=sum(len(m)for m in overlays)
  standalone={h for h in maps[-1].values()};start=(len(maps)-1)//interval*interval;anchor=set(maps[start].values())
  required_if_anchor=standalone-anchor
  results.append(dict(block=block,anchor_interval=interval,metadata_rows=rows,metadata_bytes=48*rows,actual_unique_payload=sum(len(zlib.compress(v,3))+48 for v in payload.values()),lookup=lookup,
      latest_random_mean=statistics.mean(last),latest_random_max=max(last),total_exact_queries=exact,
      latest_standalone=sum(len(zlib.compress(payload[h],3))+48 for h in standalone),
      latest_anchor_relative=sum(len(zlib.compress(payload[h],3))+48 for h in required_if_anchor),
      anchor_cut=start,latest_direct_rows=len(maps[-1])))
print(json.dumps(results,sort_keys=True,separators=(',',':')))
