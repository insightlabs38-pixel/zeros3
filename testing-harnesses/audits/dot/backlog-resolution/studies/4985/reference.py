"""Exact triangle-tile raw geometry, external Zstd3 wire estimates, full proof cache trace."""
import pathlib,sys,json,hashlib,struct,collections
import numpy as np,zstandard as zstd
def varint(x):
 out=bytearray()
 while x>=128:out.append((x&127)|128);x>>=7
 out.append(x);return bytes(out)
def rawtile(rs,span,width):
 by=collections.defaultdict(list)
 for r,c,v in rs:by[r%span].append((c%span,v))
 coords=bytearray();values=bytearray();last=None
 for r,cs in sorted(by.items()):
  coords+=varint(r+1 if last is None else r-last)+varint(len(cs));last=r;prev=None
  for c,v in cs:
   coords+=varint(c+1 if prev is None else c-prev);prev=c
   values+=v.to_bytes(width,'little')
 prefix=varint(len(by))+varint(len(coords))+coords
 return bytes([0])+prefix+values,bytes([1])+prefix+b''.join(values[i::width] for i in range(width))
def replay(trace,sizes,wires,cap,policy):
 cache=collections.OrderedDict();charged=0;miss=hit=peak=0;raw=wire=0;remaining=collections.Counter(trace);positions={}
 for i,k in enumerate(trace):positions[k]=i
 for i,k in enumerate(trace):
  remaining[k]-=1
  if k in cache:
   hit+=1;charged-=sizes[k];del cache[k] # second and final use
   assert remaining[k]==0
   continue
  miss+=1;raw+=sizes[k];wire+=wires[k]
  if remaining[k]==0 or sizes[k]>cap:continue
  if policy=='lru':
   while cache and charged+sizes[k]>cap:
    v,_=cache.popitem(last=False);charged-=sizes[v]
   if charged+sizes[k]<=cap:cache[k]=True;charged+=sizes[k]
  else:
   # Refuse farthest-consumer tiles first, including a new arrival;
   # never evict near consumers just to admit a farther new tile.
   evict=[];needed=charged+sizes[k]-cap;gain=0
   if needed>0:
    for v in sorted(cache,key=lambda x:(positions[x],sizes[x],x),reverse=True):
     if positions[v]<=positions[k]:break
     evict.append(v);gain+=sizes[v]
     if gain>=needed:break
   if needed<=0 or gain>=needed:
    for v in evict:charged-=sizes[v];del cache[v]
    cache[k]=True;charged+=sizes[k]
  peak=max(peak,charged);assert charged<=cap
 return dict(hits=hit,misses=miss,raw_charge=raw,external_zstd_wire_charge=wire,peak_raw_cache=peak)
for root,manifest,setname in [(pathlib.Path(sys.argv[1]),'studies/4942/out/source.json','small'),(pathlib.Path(sys.argv[2]),'studies/4946/out/source.json','wide')]:
 for a in json.load(open(manifest)):
  b=(root/a['file']).read_bytes();assert hashlib.sha256(b).hexdigest()==a['wireSHA'];lines=[l for l in b.splitlines()[1:] if l and not l.startswith(b'%')];width=a['width'];rs=[]
  for l in lines[1:]:
   r,c,x=l.split();v=int(np.array([float(x)],dtype='<f'+str(width)).view('<u'+str(width))[0]);r=int(r)-1;c=int(c)-1;rs.append((r,c,v))
  rs.sort();assert len(rs)==a['stored']
  full=[]
  for r,c,v in rs:
   full.append((r,c,v))
   if r!=c:full.append((c,r,v^(1<<(width*8-1) if a['mode']=='skew-symmetric' else 0)))
  h=hashlib.sha256(b'ZeroS3 sparse float bits v1\0'+struct.pack('<QQQ',a['rows'],a['dim'],width))
  for r,c,v in sorted(full):h.update(struct.pack('<QQQ',r,c,v))
  assert h.hexdigest()==a['sourceSHA']
  for span in (16,64,128):
   tiles=collections.defaultdict(list)
   for x in rs:tiles[x[0]//span,x[1]//span].append(x)
   zc=zstd.ZstdCompressor(level=3);sizes={};wires={}
   for k,v in tiles.items():
    r,q=rawtile(v,span,width);assert len(r)==len(q)
    sizes[k]=len(r);wires[k]=min(len(zc.compress(r)),len(zc.compress(q)))
   blockids=sorted(set(x for p in tiles for x in p));trace=[p for block in blockids for p in sorted(tiles) if block in p]
   assert len(trace)==sum(1 if x==y else 2 for x,y in tiles)
   base=replay(trace,sizes,wires,0,'lru')
   for cap in (64<<10,256<<10,1<<20,4<<20):
    for policy in ('lru','nearer'):
     x=replay(trace,sizes,wires,cap,policy)
     print(json.dumps(dict(sourceSet=setname,name=a['name'],span=span,tiles=len(tiles),touches=len(trace),cap=cap,policy=policy,base_raw=base['raw_charge'],base_external_wire=base['external_zstd_wire_charge'],one_read_raw=sum(sizes.values()),one_read_external_wire=sum(wires.values()),sourceSHA=a['sourceSHA'],**x),sort_keys=True),flush=True)
