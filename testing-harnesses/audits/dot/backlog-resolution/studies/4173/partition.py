import pathlib,sys,json,hashlib,struct,pyarrow as pa
p=pathlib.Path(sys.argv[1])
def sha(x):return hashlib.sha256(x).hexdigest()
def field(b,t,i):
 vt=t-struct.unpack_from('<i',b,t)[0];n=struct.unpack_from('<H',b,vt)[0];slot=vt+4+2*i
 if slot+2>vt+n:return None
 off=struct.unpack_from('<H',b,slot)[0];return t+off if off else None
def indirect(b,o):return o+struct.unpack_from('<I',b,o)[0]
def extent(md,typ,body):
 t=struct.unpack_from('<I',md)[0]
 if typ=='schema':assert not body;return []
 rec=indirect(md,field(md,t,2))
 if typ=='dictionary':rec=indirect(md,field(md,rec,1))
 else:assert typ=='record batch'
 at=field(md,rec,2)
 if at is None:return []
 v=indirect(md,at);n=struct.unpack_from('<I',md,v)[0];assert v+4+16*n<=len(md)
 return [struct.unpack_from('<qq',md,v+4+16*i) for i in range(n)]
result=[]
for d in sorted(p.iterdir()):
 if not d.is_dir():continue
 files=[]
 for f in sorted(d.glob('*.arrows')):
  raw=f.read_bytes();rd=pa.BufferReader(raw);arms={'packed':[],'component':[]}
  def add(a,off,size):
   if size:arms[a].append(dict(offset=off,size=size,sha=sha(raw[off:off+size])))
  while rd.tell()<len(raw):
   start=rd.tell()
   try:m=pa.ipc.read_message(rd)
   except EOFError:
    assert raw[start:]==b'\xff'*4+b'\0'*4
    for a in arms:add(a,start,8)
    break
   md=m.metadata.to_pybytes();body=m.body.to_pybytes() if m.body else b'';off=start+8+len(md)
   assert raw[start:rd.tell()]==b'\xff'*4+struct.pack('<I',len(md))+md+body
   for a in arms:add(a,start,off-start)
   add('packed',off,len(body));pos=0
   for x,n in sorted((x,n) for x,n in extent(md,str(m.type),body) if n):
    assert 0<=pos<=x<=len(body) and 0<n<=len(body)-x
    add('component',off+pos,x-pos);add('component',off+x,n);pos=x+n
   add('component',off+pos,len(body)-pos)
  for a,spans in arms.items():
   pos=0
   for q in spans:assert q['offset']==pos;pos+=q['size']
   assert pos==len(raw)
  files.append(dict(name=f.relative_to(p).as_posix(),size=len(raw),sha=sha(raw),**arms))
 result.append(dict(name=d.name,files=files))
print(json.dumps(result,separators=(',',':'),sort_keys=True))
