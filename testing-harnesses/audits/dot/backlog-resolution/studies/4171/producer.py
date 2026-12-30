"""Local immutable-storage reference inspired by Arrow dissociated IPC.
Packed type-0 body only; component extent catalog is our storage experiment,
not a claim of implementing type-1 remote addresses, transport, or GPU IPC.
"""
import pathlib,sys,json,struct,hashlib,random,collections,pyarrow as pa
p=pathlib.Path(sys.argv[1]);mf=json.loads(pathlib.Path(sys.argv[2]).read_text())
def sha(x):return hashlib.sha256(x).hexdigest()
def field(b,t,i):
 vt=t-struct.unpack_from('<i',b,t)[0];size=struct.unpack_from('<H',b,vt)[0];slot=vt+4+2*i
 if slot+2>vt+size:return None
 off=struct.unpack_from('<H',b,slot)[0];return t+off if off else None
def indirect(b,o):return o+struct.unpack_from('<I',b,o)[0]
def extents(md,typ,body):
 t=struct.unpack_from('<I',md)[0]
 if typ=='schema':assert not body;return []
 rec=indirect(md,field(md,t,2))
 if typ=='dictionary':rec=indirect(md,field(md,rec,1))
 else:assert typ=='record batch'
 at=field(md,rec,2)
 if at is None:return []
 v=indirect(md,at);n=struct.unpack_from('<I',md,v)[0];assert v+4+16*n<=len(md)
 rows=[]
 for i in range(n):
  off,size=struct.unpack_from('<qq',md,v+4+16*i)
  assert 0<=off<=len(body) and 0<=size<=len(body)-off
  rows.append((off,size))
 return rows
def put(d,b):
 h=sha(b)
 if h in d:assert d[h]==b
 else:d[h]=b
 return h
arms={k:{} for k in ('files','packed','component')};stats=[];rng=random.Random(4171)
for name in [x['file'] for x in mf['sources']]+['merged.arrows']:
 raw=(p/name).read_bytes();put(arms['files'],raw);rd=pa.BufferReader(raw)
 metadata=[];packed={};pieces={};ordinals=[];buffer_occ=0;pad_occ=0;body_bytes=0;meta_bytes=0;selected=0;seen_types=collections.Counter()
 while rd.tell()<len(raw):
  start=rd.tell()
  try:m=pa.ipc.read_message(rd)
  except EOFError:
   assert raw[start:]==b'\xff'*4+b'\0'*4;break
  end=rd.tell();kind=str(m.type);seen_types[kind]+=1
  md=m.metadata.to_pybytes();body=m.body.to_pybytes() if m.body is not None else b''
  n=len(metadata);body_bytes+=len(body);meta_bytes+=len(md)
  assert raw[start:end]==b'\xff'*4+struct.pack('<I',len(md))+md+body
  frame=bytes([1])+struct.pack('<I',n)+md
  metadata.append(frame)
  if kind!='schema':
   packed[n]=body
   put(arms['packed'],body)
   rows=extents(md,kind,body)
   spans=[];pos=0
   for off,size in sorted((a,b) for a,b in rows if b):
    assert off>=pos
    if off>pos:
     pad=body[pos:off];spans.append((pos,len(pad),put(arms['component'],pad),'padding'));pad_occ+=1
    v=body[off:off+size]
    spans.append((off,size,put(arms['component'],v),'buffer'));buffer_occ+=1;pos=off+size
   if pos<len(body):
    pad=body[pos:];spans.append((pos,len(pad),put(arms['component'],pad),'padding'));pad_occ+=1
   pieces[n]=spans
   for off,size in rows:
    if not size:continue
    k=next(x for x in spans if x[:2]==(off,size))
    assert arms['component'][k[2]]==body[off:off+size];selected+=1
  else:assert n==0 and not body
  ordinals.append((n,kind,sha(md),sha(body),len(body)))
 metadata.append(bytes([0])+struct.pack('<I',len(metadata)))
 # Unordered delivery within one local stream model; no remote transport used.
 rng.shuffle(metadata);metadata.sort(key=lambda b:struct.unpack_from('<I',b,1)[0])
 tags=[(n,b) for n,b in packed.items()];rng.shuffle(tags);tagged=dict(tags)
 out=[];component=[]
 for n,frame in enumerate(metadata):
  assert struct.unpack_from('<I',frame,1)[0]==n
  if frame[0]==0:
   assert n==len(ordinals);out.append(b'\xff'*4+b'\0'*4);component.append(out[-1]);break
  md=frame[5:];o=ordinals[n];assert sha(md)==o[2]
  a=tagged.get(n,b'');assert len(a)==o[4] and sha(a)==o[3]
  pre=b'\xff'*4+struct.pack('<I',len(md))+md
  out.append(pre+a)
  b=b''.join(arms['component'][h] for off,size,h,kind in pieces.get(n,[]))
  assert b==a;component.append(pre+b)
 restored=b''.join(component);assert b''.join(out)==restored==raw
 expected=pa.ipc.open_stream(raw).read_all();actual=pa.ipc.open_stream(restored).read_all();assert actual.equals(expected)
 stats.append(dict(file=name,sha=sha(raw),original_bytes=len(raw),body_bytes=body_bytes,meta_bytes=meta_bytes,messages=dict(seen_types),rows=actual.num_rows,buffers=buffer_occ,padding=pad_occ,selected=selected,body_recipe_model_bytes=sum(8+32 for n,a in packed.items()),component_recipe_model_bytes=sum(16+32 for spans in pieces.values() for x in spans)))
print(json.dumps(dict(arrow=pa.__version__,sources=stats,arms={k:dict(unique=len(v),payload=sum(map(len,v.values())),model_alloc4096=sum((len(b)+4095)//4096*4096 for b in v.values())) for k,v in arms.items()}),indent=2,sort_keys=True))
