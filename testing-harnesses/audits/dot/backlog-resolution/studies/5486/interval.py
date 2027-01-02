import pathlib,tarfile,hashlib,collections,json,struct,gzip,bisect,statistics
p=pathlib.Path('/tmp/zs-caida5484/as-caida.tar.gz');out=pathlib.Path(__file__).resolve().parent/'out'
assert hashlib.sha256(p.read_bytes()).hexdigest()=='6e06d0f4345d9e7f30bbe44bad9f67424abb956f8324bc2ce99c76a852f6c116'
def packed(edges):
 return b''.join(struct.pack('<IIb',*e) for e in sorted(edges))
def digest(e):return hashlib.sha256(packed(e)).hexdigest()
def snapshots():
 with tarfile.open(p,'r:gz') as z:
  for f in z:
   if not f.isfile() or not f.name.endswith('.txt'):continue
   raw=z.extractfile(f).read()
   edges={tuple(map(int,l.split())) for l in raw.splitlines() if l.strip() and not l.startswith(b'#')}
   assert all(0<=a<2**32 and 0<=b<2**32 and k in (-1,0,1,2)for a,b,k in edges)
   yield f.name,hashlib.sha256(raw).hexdigest(),edges
intervals=collections.defaultdict(list);active={};manifest={};last=None;prev=set();snapshotBytes=0;deltaBytes=0;examples={};changed=0
# Reverse scan in actual archive order; intervals are half-open chronological snapshot ordinals.
for rev,(name,rsha,e) in enumerate(snapshots()):
 i=121-rev
 if last is not None:assert name<last
 last=name
 gone=prev-e;added=e-prev
 for k in gone:intervals[k].append((i+1,active.pop(k)))
 for k in added:active[k]=i+1
 full=gzip.compress(packed(e),compresslevel=6,mtime=0)
 snapshotBytes+=len(full)
 delta=gzip.compress(struct.pack('<II',len(gone),len(added))+packed(gone)+packed(added),compresslevel=6,mtime=0)
 deltaBytes+=len(delta);changed+=len(gone)+len(added)
 manifest[i]={'name':name,'raw_sha256':rsha,'graph_sha256':digest(e),'edges':len(e),'snapshot_gzip':len(full),'reverse_delta_gzip':len(delta)}
 if i in (0,1,30,61,91,115,116,119,120,121):
  by=[collections.defaultdict(list),collections.defaultdict(list)]
  for a,b,l in e:by[0][a].append((b,l));by[1][b].append((a,l))
  for d in range(2):
   keys=sorted(by[d],key=lambda v:(-len(by[d][v]),v))[:12];vs=sorted(by[d]);keys+=vs[::max(1,len(vs)//32)]
   for v in set(keys):examples[d,i,v]=sorted(by[d][v])
 prev=e
 assert len(active)==len(e)
 print('snapshot',i,name,len(e),len(intervals),flush=True)
assert len(manifest)==122
for k,end in active.items():intervals[k].append((0,end))
for k,l in intervals.items():
 l.sort();assert all(0<=a<b<=122 for a,b in l) and all(x[1]<y[0] for x,y in zip(l,l[1:]))
def vu(x):
 assert x>=0
 b=bytearray()
 while x>=128:b.append((x&127)|128);x>>=7
 b.append(x)
 return bytes(b)
def du(b,i):
 x=0
 for shift in range(0,64,7):
  if i>=len(b):raise ValueError('truncated')
  v=b[i];i+=1;x|=(v&127)<<shift
  if v<128:return x,i
 raise ValueError('varint')
meta=json.dumps([manifest[i]for i in range(122)],sort_keys=True,separators=(',',':')).encode()
def serialize(direction):
 members=collections.defaultdict(list)
 for (a,b,l),spans in intervals.items():
  v,w=(a,b)if direction==0 else(b,a)
  members[v].append((w,l,spans))
 ids=sorted(members);blocks=[];dirent=[]
 for start in range(0,len(ids),128):
  vv=ids[start:start+128];raw=bytearray(vu(len(vv)));prior=0
  for v in vv:
   raw+=vu(v-prior);prior=v
   ls=sorted(members[v]);raw+=vu(len(ls));near=0
   for w,l,sp in ls:
    raw+=vu(w-near)+bytes((l+1,))+vu(len(sp));near=w;end=0
    for a,b in sp:raw+=vu(a-end)+vu(b-a);end=b
  b=gzip.compress(bytes(raw),compresslevel=6,mtime=0);blocks.append(b);dirent.append((vv[0],vv[-1],len(raw),len(b),hashlib.sha256(b).digest()))
 header=struct.pack('<4sIII',b'ZGT1',direction,len(meta),len(blocks))+hashlib.sha256(meta).digest()+meta
 offset=len(header)+60*len(blocks)+32;table=[]
 for first,last,raw,sz,h in dirent:table.append(struct.pack('<IIQQI',first,last,offset,raw,sz)+h);offset+=sz
 tb=b''.join(table);assert len(tb)==60*len(blocks)
 blob=header+tb+hashlib.sha256(tb).digest()+b''.join(blocks);assert len(blob)==offset
 (out/f'dir{direction}.carrier').write_bytes(blob)
 return blob
def decode(blob):
 magic,d,ml,n=struct.unpack_from('<4sIII',blob);assert magic==b'ZGT1' and d in (0,1) and hashlib.sha256(blob[48:48+ml]).digest()==blob[16:48]
 assert blob[48:48+ml]==meta
 p=48+ml;table=blob[p:p+60*n];assert hashlib.sha256(table).digest()==blob[p+60*n:p+60*n+32]
 descriptors=[]
 for k in range(n):
  a,b,off,raw,sz=struct.unpack_from('<IIQQI',table,k*60);h=table[k*60+28:k*60+60]
  assert a<=b and (not descriptors or a>descriptors[-1][1]);assert off==(descriptors[-1][2]+descriptors[-1][4] if descriptors else p+60*n+32)
  descriptors.append((a,b,off,raw,sz,h))
 assert descriptors[-1][2]+descriptors[-1][4]==len(blob)
 return d,descriptors,p+60*n+32
def getblock(blob,r):
 a,b,off,raw,sz,h=r;data=blob[off:off+sz]
 assert hashlib.sha256(data).digest()==h
 v=gzip.decompress(data);assert len(v)==raw
 n,i=du(v,0);assert 0<n<=128;prior=0;records={}
 for _ in range(n):
  t,i=du(v,i);prior+=t;assert prior not in records
  c,i=du(v,i);near=0;ls=[]
  for _ in range(c):
   x,i=du(v,i);near+=x;l=v[i]-1;i+=1;assert l in (-1,0,1,2)
   m,i=du(v,i);sp=[];end=0
   for _ in range(m):
    dt,i=du(v,i);ln,i=du(v,i);a=end+dt;b=a+ln;assert ln>0 and b<=122;sp.append((a,b));end=b
   assert sp;ls.append((near,l,sp))
  records[prior]=ls
 assert i==len(v) and min(records)==r[0] and max(records)==r[1]
 return records
summary={};starts=[[]for _ in range(123)];ends=[[]for _ in range(123)]
for direction in range(2):
 blob=serialize(direction);d,dd,charge=decode(blob);assert d==direction
 count=0;intervalCount=0
 for r in dd:
  m=getblock(blob,r)
  for v,ls in m.items():
   for w,l,sp in ls:
    key=(v,w,l)if d==0 else(w,v,l)
    assert intervals[key]==sp;count+=1;intervalCount+=len(sp)
    if d==0:
     for a,b in sp:starts[a].append(key);ends[b].append(key)
 assert count==len(intervals)
 # Exact selective queries: each cold member independently authenticated.
 sizes=[];queries=0
 for (k,g,v),want in examples.items():
  if k!=direction:continue
  i=bisect.bisect_right([x[0]for x in dd],v)-1;assert i>=0
  block=getblock(blob,dd[i]);ls=block.get(v,[])
  got=[(w,l)for w,l,sp in ls if any(a<=g<b for a,b in sp)]
  assert got==want,(d,g,v);sizes.append(dd[i][4]);queries+=1
 summary[str(direction)]={'bytes':len(blob),'metadata':charge,'blocks':len(dd),'distinct_edges':count,'intervals':intervalCount,'selective_queries':queries,'selected_median_gzip_bytes':statistics.median(sizes),'selected_max_gzip_bytes':max(sizes),'sha256':hashlib.sha256(blob).hexdigest()}
# Reconstruct the complete graph independently from decoded active interval events,
# comparing full sorted original triple digest for every chronological generation.
current=set()
for i in range(122):
 for k in ends[i]:current.remove(k)
 for k in starts[i]:assert k not in current;current.add(k)
 assert len(current)==manifest[i]['edges'] and digest(current)==manifest[i]['graph_sha256'],i
for k in ends[122]:current.remove(k)
assert not current
result={'source_sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'snapshots':122,'snapshot_payload_gzip':snapshotBytes,'reverse_delta_payload_gzip':deltaBytes,'change_events_including_initial':changed,'directions':summary,'revision_manifest':[manifest[i]for i in range(122)]}
(out/'interval.json').write_text(json.dumps(result,indent=2)+'\n');print(summary,'snapshots',snapshotBytes,'deltas',deltaBytes,flush=True)
