"""Lineage-aware temporal page index reference across actual SQLite forks."""
import hashlib,json,pathlib,struct,sys,zlib
base=pathlib.Path(sys.argv[1]);root=pathlib.Path(__file__).resolve().parents[1]
main=json.loads((root/'3789/out/producer.json').read_text())
branches=json.loads((root/'3747/out/producer.json').read_text())['stages']
def sha(b):return hashlib.sha256(b).hexdigest()
roots=[];bodies={}
def add(name,parent,path,size,digest):
 raw=path.read_bytes();assert len(raw)==size and sha(raw)==digest and len(raw)%4096==0 and raw[:16]==b'SQLite format 3\x00'
 pages=[]
 for i in range(0,len(raw),4096):
  b=raw[i:i+4096];h=hashlib.sha256(b).digest();assert bodies.setdefault(h,b)==b;pages.append(h)
 roots.append(dict(name=name,parent=parent,path=str(path),sha=digest,pages=pages))
for i,r in enumerate(main):add(f'main-{i}',i-1,base/'zs-chain3789-a'/f'cut{i:02}.sqlite',r['bytes'],r['sha'])
for name in ('left-checkpoint','right-checkpoint'):
 s=next(x for x in branches if x['stage']==name);v=next(x for x in s['files'] if x['name']=='db.sqlite')
 add(name,0,base/'zs-wal3747'/name/'db.sqlite',v['size'],v['sha'])
G=len(roots);P=max(len(r['pages']) for r in roots);assert G==19 and G<=64
anc=[]
for i,r in enumerate(roots):
 p=r['parent'];assert p<i;anc.append((1<<i)|(anc[p] if p>=0 else 0))
counts=[len(r['pages']) for r in roots]
def get(g,p):
 a=roots[g]['pages'];return a[p] if p<len(a) else None
u32=lambda x:struct.pack('<I',x)
u64=lambda x:struct.pack('<Q',x)
u16=lambda x:struct.pack('<H',x)
# Directory and event mask allow nearest ancestor selection with one bitwise
# intersection and ordinal popcount. The graph header pays actual bytes.
header=b'TPG1'+u32(G)+u32(P)+b''.join(map(u32,counts))+b''.join(struct.pack('<h',r['parent']) for r in roots)+b''.join(map(u64,anc))
offsets=[];masks=[];payload=bytearray();events=0
for p in range(P):
 offsets.append(len(payload));mask=0
 for g,r in enumerate(roots):
  h=get(g,p);prev=get(r['parent'],p) if r['parent']>=0 else None
  if h is not None and h!=prev:
   mask|=1<<g;payload.extend(h);events+=1
 masks.append(mask)
offsets.append(len(payload))
wire=header+b''.join(map(u32,offsets))+b''.join(map(u64,masks))+payload
directory=len(header);mask_base=directory+4*(P+1);payload_base=mask_base+8*P
def graph_get(g,p):
 if p>=counts[g]:return None
 mask=struct.unpack_from('<Q',wire,mask_base+8*p)[0]
 a=struct.unpack_from('<Q',wire,12+4*G+2*G+8*g)[0]
 match=mask&a;assert match
 event=match.bit_length()-1
 rank=(mask&((1<<event)-1)).bit_count()
 off=struct.unpack_from('<I',wire,directory+4*p)[0]+32*rank
 return bytes(wire[payload_base+off:payload_base+off+32])
def lineage(g):
 out=[]
 while g>=0:out.append(g);g=roots[g]['parent']
 return out[::-1]
queries=0;histories=0;physical=0
for g,r in enumerate(roots):
 h=hashlib.sha256()
 for p in range(P):
  v=graph_get(g,p);assert v==get(g,p),(g,p)
  if v is not None:h.update(bodies[v]);physical+=1
  q=[graph_get(i,p) for i in lineage(g)]
  want=[get(i,p) for i in lineage(g)]
  assert q==want;histories+=len(q);queries+=1
 assert h.hexdigest()==r['sha']
# Alternate baseline temporal linearizations store all roots exactly, but
# lineage history must use parent graph, never their enumeration order.
orders=[
 ('main-then-siblings',list(range(G))),
 ('siblings-before-main',[0,17,18,*range(1,17)]),
 ('interleaved',[0,1,2,17,3,4,5,18,*range(6,17)])
]
linear=[]
for name,order in orders:
 assert set(order)==set(range(G))
 data=bytearray();offs=[];nrec=0
 for p in range(P):
  offs.append(len(data));prev=None
  for j,g in enumerate(order):
   h=get(g,p)
   if h is not None and h!=prev:data.extend(u16(j));data.extend(h);nrec+=1
   prev=h
 offs.append(len(data))
 head=b'TPL1'+u32(G)+u32(P)+b''.join(map(u32,[counts[g] for g in order]))+b''.join(map(u16,order))
 raw=head+b''.join(map(u32,offs))+data
 # Exact linear point replay for all roots, not path ancestry.
 for p in range(P):
  current=None;pos=offs[p];end=offs[p+1]
  for j,g in enumerate(order):
   if pos<end and struct.unpack_from('<H',data,pos)[0]==j:current=bytes(data[pos+2:pos+34]);pos+=34
   assert (current if p<counts[g] else None)==get(g,p)
  assert pos==end
 linear.append(dict(order=name,events=nrec,bytes=len(raw),zlib3=len(zlib.compress(raw,3)),sha=sha(raw)))
full=header+b''.join(b''.join(r['pages']) for r in roots)
print(json.dumps(dict(roots=[{k:v for k,v in r.items() if k!='pages'} for r in roots],page_counts=counts,logical_root_positions=physical,exact_graph_queries=queries,exact_history_points=histories,graph_events=events,graph_bytes=len(wire),graph_zlib3=len(zlib.compress(wire,3)),graph_sha=sha(wire),full_graph_bytes=len(full),full_graph_zlib3=len(zlib.compress(full,3)),linear=linear),sort_keys=True,separators=(',',':')))
