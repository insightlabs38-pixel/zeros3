import hashlib,json,math,pathlib,random,struct,sys,collections
import laspy,numpy as np
from laspy.copc import CopcReader,HierarchyPage,Bounds,load_octree_for_query
root=pathlib.Path(sys.argv[1]);rows=[x for x in json.loads(pathlib.Path('studies/4215/out/result.json').read_text())['rows'] if x['file'].endswith('.copc.laz')]
def sha(b):return hashlib.sha256(b).hexdigest()
def key(k):return k.level,k.x,k.y,k.z
def overlaps(center,half,k,lo,hi):
 d,x,y,z=k;s=(2*half)/2**d;base=np.array(center)-half;mn=base+np.array([x,y,z])*s;mx=mn+s
 return bool(np.all((mn<=hi)&(mx>=lo)))
def multiset(a):
 if not len(a):return sha(b'')
 v=np.ascontiguousarray(a).view(np.dtype(('V',a.dtype.itemsize))).reshape(-1)
 return sha(np.sort(v).tobytes())
out=[]
for f in rows:
 p=root/f['file'];b=p.read_bytes();assert sha(b)==f['sourceSHA'];q=f['physical']
 assert q['version']=='1.4' and q['format'] in (6,7,8) and q['compressed'] and q['header']==375
 v=q['vlrs'][0];assert bytes.fromhex(v['user']).rstrip(b'\0')==b'copc' and v['id']==1 and v['size']==160 and v['header']==375
 z=struct.unpack_from('<5d2Q2d11Q',b,v['payload']);center=z[:3];half,spacing=z[3:5];rootOff,rootSize=z[5:7];assert all(math.isfinite(t) for t in center+(half,spacing,)) and half>0 and spacing>0 and not any(z[9:])
 spans=[(x['payload'],x['payload']+x['size']) for x in q['vlrs']+q['evlrs'] if bytes.fromhex(x['user']).rstrip(b'\0')==b'copc' and x['id']==1000];assert len(spans)==1
 pages=[];nodes={};seen=set();active=[((0,0,0,0),rootOff,rootSize)];pointers=set()
 while active:
  parent,off,n=active.pop();assert n>0 and n%32==0 and any(a<=off and off+n<=z for a,z in spans) and (off,n) not in seen;seen.add((off,n))
  data=b[off:off+n];oracle=HierarchyPage.from_bytes(data);local={};entries=[]
  for i in range(0,n,32):
   a=struct.unpack_from('<4iQii',data,i);k=a[:4];start,size,count=a[4:];d,x,y,z=k
   assert d>=0 and d<=31 and min(x,y,z)>=0 and max(x,y,z)<(1<<d) and k not in local
   assert d>=parent[0] and tuple(v>>(d-parent[0]) for v in k[1:])==parent[1:]
   local[k]=(start,size,count);entries.append(dict(key=k,offset=start,size=size,points=count))
   if count==-1:
    assert k not in pointers and size>0;pointers.add(k);active.append((k,start,size))
   elif count>=0:
    assert k not in nodes
    if count==0:assert start==size==0
    else:assert size>0 and q['pointOffset']<=start and start+size<=q['pointEnd']
    nodes[k]=(start,size,count)
   else:raise ValueError('negative count')
  assert parent in local
  assert local=={key(k):(x.offset,x.byte_size,x.point_count) for k,x in oracle.entries.items()}
  pages.append(dict(parent=parent,offset=off,size=n,sha=sha(data),entries=entries))
 assert pointers<=nodes.keys() and (0,0,0,0) in nodes
 for k in nodes:
  if k[0]>0:assert (k[0]-1,k[1]>>1,k[2]>>1,k[3]>>1) in nodes
 for spans2 in ([x for x in seen],[(o,n) for o,n,c in nodes.values() if c>0]):
  end=-1
  for o,n in sorted(spans2):assert end<=o;end=o+n
 assert sum(x[2] for x in nodes.values())==q['points']
 rng=random.Random(4218);queries=[]
 whole=laspy.read(p,laz_backend=laspy.LazBackend.Lazrs)
 with CopcReader.open(p) as reader:
  oracle=load_octree_for_query(reader.source,reader.copc_info,reader.root_page)
  actual={key(x.key):(x.offset,x.byte_size,x.point_count) for x in oracle};assert actual==nodes
  allp=reader.query();assert len(allp)==len(whole.points) and multiset(allp.array)==multiset(whole.points.array)
  levels=sorted(set(k[0] for k in nodes));lo=np.array(center)-half;hi=np.array(center)+half
  for lv in levels:
   expected={k:v for k,v in nodes.items() if k[0]==lv}
   ns=load_octree_for_query(reader.source,reader.copc_info,reader.root_page,level_range=range(lv,lv+1))
   assert {key(x.key):(x.offset,x.byte_size,x.point_count) for x in ns}==expected
   result=reader.query(level=lv);assert len(result)==sum(x[2] for x in expected.values())
   queries.append(dict(mode='level',level=lv,selectedNodes=len(expected),selectedChunks=sum(x[2]>0 for x in expected.values()),compressedBytes=sum(x[1] for x in expected.values()),outputPoints=len(result),pointMultisetSHA=multiset(result.array)))
  for i in range(12):
   start=np.array([rng.random()*.85 for _ in range(3)]);end=start+(.1 if i%2==0 else .15)
   a=lo+(hi-lo)*start;z=lo+(hi-lo)*end
   expected={k:v for k,v in nodes.items() if overlaps(center,half,k,a,z)}
   ns=load_octree_for_query(reader.source,reader.copc_info,reader.root_page,query_bounds=Bounds(a,z))
   assert {key(x.key):(x.offset,x.byte_size,x.point_count) for x in ns}==expected
   selected=reader.query(bounds=Bounds(a,z))
   amin=np.round((a-whole.header.offsets)/whole.header.scales).astype(np.int32);amax=np.round((z-whole.header.offsets)/whole.header.scales).astype(np.int32)
   mask=(whole.X>=amin[0])&(whole.X<=amax[0])&(whole.Y>=amin[1])&(whole.Y<=amax[1])&(whole.Z>=amin[2])&(whole.Z<=amax[2])
   exp=whole.points.array[mask]
   assert len(selected)==len(exp) and multiset(selected.array)==multiset(exp)
   queries.append(dict(mode='box',min=a.tolist(),max=z.tolist(),selectedNodes=len(expected),selectedChunks=sum(x[2]>0 for x in expected.values()),compressedBytes=sum(x[1] for x in expected.values()),outputPoints=len(selected),pointMultisetSHA=multiset(selected.array)))
 out.append(dict(file=f['file'],sourceSHA=f['sourceSHA'],points=q['points'],infoOffset=v['payload'],infoSHA=sha(b[v['payload']:v['payload']+160]),center=list(center),half=half,spacing=spacing,rootOffset=rootOff,rootSize=rootSize,pages=pages,positiveNodes=sum(x[2]>0 for x in nodes.values()),allNodes=len(nodes),allChunkBytes=sum(x[1] for x in nodes.values()),pointMultisetSHA=multiset(whole.points.array),queries=queries))
print(json.dumps(out,separators=(',',':')))
